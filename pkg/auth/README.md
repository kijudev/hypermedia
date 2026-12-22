# auth

`pkg/auth` is users, roles and email and password login with server-side sessions, as one feature module: models, `Service`, its (unexported) SQLite repository, migrations, the HTTP glue (`Web`: cookie and middleware) and the forms. Passwords use [secure](../secure/README.md) (Argon2id and the policy).

```
pkg/auth/
  model.go             Role, Permission and the rules table; User, UserPublic, UserCreate, UserUpdate; Session, SignedIn, Meta
  const.go             Field* names, CookieName, Default*
  errors.go            the errors users see, errNotFound
  msg.go               UserRegistered, PasswordChanged, SweepSessions
  service.go           Options, New, Service; Hasher, Publisher
  service_users.go     Register, CreateUser, CreateAdmin, User, Users, UpdateUser, SetRole, DeleteUser
  service_sessions.go  Login, Authenticate, Logout, ChangePassword, Sessions, Revoke*, SweepSessions
  repo.go       the repository (SQL)
  migrate.go    Migrations; migrations/*.sql
  http.go       WebOptions, NewWeb, Web; cookie and context helpers
  ui.templ      LoginForm, RegisterForm
```

The file roles are the convention for every feature module ([layout](../../doc/layout.md#file-roles)).

## Setup

```go
svc := auth.New(auth.Options{
	DB:        db,                             // *sqlite.DB; required
	Passwords: secure.NewPasswords(opts),      // auth.Hasher; required
	Publisher: bus,                            // auth.Publisher; events are dropped if nil
	Logger:    logging.Module(logger, "auth"),
})

auth.Migrations // a migrate.Module, for migrate.Up

// expired sessions: the app registers the job, so auth doesn't import jobs
jobs.Handle(q, "sweep-sessions", func(ctx context.Context, _ auth.SweepSessions) error {
	_, err := svc.SweepSessions(ctx)
	return err
})
jobs.Every(q, time.Hour, auth.SweepSessions{})
```

| Option        | Default | Meaning                                                          |
| ------------- | ------- | ---------------------------------------------------------------- |
| `IdleTimeout` | 7 days  | a session unused this long ends (`SESSION_IDLE_TIMEOUT`)         |
| `MaxAge`      | 30 days | a session ends this long after login, used or not (`SESSION_MAX_AGE`) |
| `MaxSessions` | 20      | per user; a new login ends the least recently seen beyond it     |
| `Clock`       | system  | time source; a fake one in tests                                 |

## Users and roles

```go
type User struct{ ID, Email, Name string; Role Role; CreatedAt, UpdatedAt time.Time } // the full record
type UserPublic struct{ ID, Name string; Role Role }                                     // u.Public(): safe for anyone, no email
type UserCreate struct{ Email, Name, Password string; Role Role }                        // input of Register and CreateUser
type UserUpdate struct{ Email, Name string }                                             // full replace of the profile
```

The password hash never leaves the repository, so no model carries it.

**Roles are static:** `RoleUser`, `RoleEditor`, `RoleAdmin`, one per user (`role` column with a `CHECK` listing the same values). What a role may do is one table in `model.go`:

| Role     | `PermEditContent` | `PermManageUsers` |
| -------- | :---------------: | :---------------: |
| `user`   |                   |                   |
| `editor` | yes               |                   |
| `admin`  | yes               | yes               |

Ask with `u.Can(auth.PermManageUsers)` (or `role.Can`), never by comparing roles, so a rule changes in one place. A module needing a new permission adds a `Perm*` constant and its row entries. A new role needs the table, `Roles()` and a migration changing the `CHECK`.

**Rules live in the service**, which takes the acting user (`by`), so a handler can't skip them:

| Method                              | Rule                                                                 |
| ----------------------------------- | -------------------------------------------------------------------- |
| `Register(ctx, in, meta)`           | public sign-up; always `RoleUser` (a posted role is ignored); logs in -> `SignedIn`; publishes `UserRegistered` |
| `CreateUser(ctx, by, in)`           | `PermManageUsers`                                                    |
| `CreateAdmin(ctx, email, name)`     | no actor: the CLI bootstrap; promotes an existing user, or creates one with a generated password it returns |
| `User(ctx, id)`                     | none (lookups, bylines); unknown is `NotFound`                       |
| `Users(ctx, by)`                    | `PermManageUsers`; oldest first                                      |
| `UpdateUser(ctx, by, id, in)`       | the user themself or `PermManageUsers`; email stays unique           |
| `SetRole(ctx, by, id, role)`        | `PermManageUsers`; never your own role; never demotes the last admin |
| `DeleteUser(ctx, by, id)`           | the user themself or `PermManageUsers`; never the last admin; their sessions go too |

Handlers read inputs with `auth.UserCreateFrom(r)` and `auth.UserUpdateFrom(r)` (the `Field*` names) and guard pages with `sessions.RequirePermission(p)`.

**First admin:** `just create-admin you@example.com "Your Name"` (`go run ./cmd/web create-admin <email> [name]`). It prints a generated password once; run it again for an existing user to promote them.

## Sessions API

| Method                                        | Does                                                                              |
| --------------------------------------------- | --------------------------------------------------------------------------------- |
| `Login(ctx, email, pw, meta)`                 | -> `SignedIn`; replaces a hash made with outdated Argon2 parameters               |
| `Authenticate(ctx, token)`                    | -> `(User, Session)` for a valid token; deletes an expired session                |
| `Logout(ctx, token)`                          | ends that session; unknown tokens are fine                                        |
| `ChangePassword(ctx, sess, current, new)`     | checks `current`, ends every session, starts a new one -> `SignedIn`; publishes `PasswordChanged` |
| `Sessions(ctx, userID)`                       | live sessions, most recently seen first                                           |
| `RevokeSession(ctx, userID, sessionID)`       | ends one; another user's or unknown is `NotFound`                                 |
| `RevokeOtherSessions(ctx, userID, keepID)`    | ends all but the current one                                                      |
| `SweepSessions(ctx)`                          | deletes expired sessions -> count                                                 |

`SignedIn` is `{User, Session, Token}`: the token goes in the cookie, which expires with `Session.ExpiresAt`.

`meta` is `auth.Meta{UserAgent, IP}`, shown in the sessions list. User agents longer than 512 bytes are cut.

## Errors

All are [apperr](../apperr/README.md):

| Situation                           | Error                                                              |
| ----------------------------------- | ------------------------------------------------------------------ |
| bad input                           | `Invalid` with field codes (`email`, `name`, `password`, `role`, ...); password codes from `secure.CheckPassword` |
| email already registered            | `Invalid`, field `email` code `taken`                              |
| unknown email or wrong password     | `Unauthorized` "Invalid email or password." (the same for both)   |
| no, unknown or expired session      | `Unauthorized` "Please log in."                                    |
| wrong current password              | `Invalid`, field `current_password` code `incorrect`               |
| session to revoke not found         | `NotFound`                                                         |
| user not found                      | `NotFound` "User not found."                                       |
| missing permission                  | `Forbidden`                                                        |
| changing your own role              | `Forbidden`                                                        |
| removing or demoting the last admin | `Conflict`                                                         |

Field names are the `Field*` constants: `email`, `name`, `password`, `role`, `current_password`, `new_password`.

## Sessions

- The token (32 random bytes) goes in the cookie; the database keeps its SHA-256 (`token_hash`). Sessions also have a public `ses_...` ID, the only handle the UI and URLs see.
- A session ends at `expires_at` (login + `MaxAge`) or after `IdleTimeout` without use. `Authenticate` writes `last_seen_at` only when it is an hour stale (or a quarter of `IdleTimeout`, if shorter), so busy users don't write on every request.
- Expired sessions are deleted when seen and by the `auth.sweep_sessions` job.
- Logging in, registering and changing the password always create a new session (no fixation). Changing the password ends all others.

## Security notes

- Login takes the same time for an unknown email: it verifies against a dummy hash.
- Registering checks for a taken email inside the transaction; with SQLite's single writer and `BEGIN IMMEDIATE` there is no race. `email` is also `UNIQUE`.
- Emails are trimmed and lowercased before storing and lookup.
- Password hashing runs outside transactions, so the single writer isn't held during the slow part.

## Events

Published after the change is committed. If publishing fails (the bus is shutting down), it is logged, not returned.

| Event             | Kind                    | Fields            |
| ----------------- | ----------------------- | ----------------- |
| `UserRegistered`  | `auth.user_registered`  | `UserID`, `Email` |
| `PasswordChanged` | `auth.password_changed` | `UserID`          |

## Tables

`users`: `id` (`usr_...`), `email` (unique), `name`, `role` (`CHECK` against the roles), `password_hash` (PHC string), `created_at`, `updated_at`.

`sessions`: `id` (`ses_...`), `token_hash` (unique), `user_id` (cascade on user delete), `created_at`, `last_seen_at`, `expires_at`, `user_agent`, `ip`. Times are Unix seconds.

## HTTP: `Web`

`http.go`; the service itself stays free of `net/http` (the role test checks it), and [web](../web/README.md) never imports `auth`.

```go
sessions := auth.NewWeb(auth.WebOptions{Service: svc, Renderer: rn})

router.Use(sessions.Load)                         // current user, if any
router.With(sessions.RequireUser).Get("/account", ...)  // else redirect to LoginPath
router.With(sessions.RequireGuest).Get("/login", ...)   // else redirect to HomePath

in, err := svc.Login(ctx, r.FormValue(auth.FieldEmail), r.FormValue(auth.FieldPassword), auth.MetaFrom(r))
auth.SetCookie(w, in)
```

| Name                          | Does                                                                                      |
| ----------------------------- | ----------------------------------------------------------------------------------------- |
| `sessions.Load`               | authenticates the cookie, puts user and session in the context; a dead cookie is cleared and the request goes on anonymous; other errors go to `rn.Error` |
| `sessions.RequireUser`        | anonymous requests are redirected to `LoginPath` (`/login`); needs `Load` before it       |
| `sessions.RequireGuest`       | logged-in users are redirected to `HomePath` (`/`); for the login and register pages      |
| `sessions.RequirePermission(p)` | anonymous requests go to `LoginPath`, users without `p` get a 403; the service checks again |
| `UserCreateFrom(r)`, `UserUpdateFrom(r)` | the inputs from a posted form, by the `Field*` names                          |
| `CurrentUser(ctx)`            | `(auth.User, ok)`, in handlers and templates                                              |
| `CurrentSession(ctx)`         | `(auth.Session, ok)`, e.g. for `ChangePassword` or marking the current session            |
| `SetCookie(w, in)`, `ClearCookie(w)`, `Token(r)` | the session cookie                                                     |
| `MetaFrom(r)`                 | `auth.Meta`: `IP` is `RemoteAddr` (the direct peer, a proxy if there is one), `UserAgent` |

- **Cookie:** `__Host-session`, `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, expires with its session (`MaxAge` = `ExpiresAt - CreatedAt`, so the client clock doesn't matter). The `__Host-` prefix stops subdomains from setting it. Browsers treat `http://localhost` as secure, so dev works without TLS.
- **Where `Load` runs:** in `cmd/web`, on page routes and the 404 handler, not on `/static/*` (no database lookups for assets).

## Forms

`ui.templ` has the forms as fragments, built from [ui](../ui/README.md); the app's pages wrap them (layout, heading, links), since only the app knows its shell:

```templ
@auth.LoginForm(auth.FormProps{Action: "/login", State: f})
@auth.RegisterForm(auth.FormProps{Action: "/register", State: f}) // name, email, password
```

Field names are the `Field*` constants (`FieldEmail`, `FieldPassword`, `FieldCurrentPassword`, `FieldNewPassword`): the forms post them, handlers read them and validation errors name them, so the three can't drift apart. Forms use only kit components, no CSS of their own.

## In the app

`cmd/web/auth.go` has `GET`/`POST /login`, `GET`/`POST /register` and `POST /logout`; `pkg/views/auth.templ` has the pages around the forms. Forms post with Datastar and still work as plain HTML forms without JavaScript. Errors land in the error slots ([web](../web/README.md#errors)); success sets the cookie and redirects home.
