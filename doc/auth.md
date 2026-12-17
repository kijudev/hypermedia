# auth

`pkg/auth` is email and password login with server-side sessions: types, `Service`, the `Repository` interface, the SQLite repository and migrations in one package. Passwords use [secure](secure.md) (Argon2id and the policy).

## Setup

```go
svc := auth.NewService(auth.Options{
	DB:        db,                             // dbtx.Transactor; required
	Repo:      auth.NewSQLiteRepo(db.Conn()),  // required
	Passwords: secure.NewPasswords(opts),      // auth.Hasher; required
	Publisher: bus,                            // auth.Publisher; events are dropped if nil
	Logger:    logging.Module(logger, "auth"),
})

migrate.Module{Name: "auth", FS: auth.Migrations}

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

## Service

| Method                                        | Does                                                                              |
| --------------------------------------------- | --------------------------------------------------------------------------------- |
| `Register(ctx, email, pw, meta)`              | validates, creates the user, logs in -> `SignedIn`; publishes `UserRegistered` |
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

All are [apperr](apperr.md):

| Situation                           | Error                                                              |
| ----------------------------------- | ------------------------------------------------------------------ |
| bad input                           | `Invalid` with field codes (`email`, `password`, ...); password codes from `secure.CheckPassword` |
| email already registered            | `Invalid`, field `email` code `taken`                              |
| unknown email or wrong password     | `Unauthorized` "Invalid email or password." (the same for both)   |
| no, unknown or expired session      | `Unauthorized` "Please log in."                                    |
| wrong current password              | `Invalid`, field `current_password` code `incorrect`               |
| session to revoke not found         | `NotFound`                                                         |

Field names: `email`, `password` (register, login), `current_password`, `new_password` (change password).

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

`users`: `id` (`usr_...`), `email` (unique), `password_hash` (PHC string), `created_at`, `updated_at`.

`sessions`: `id` (`ses_...`), `token_hash` (unique), `user_id` (cascade on user delete), `created_at`, `last_seen_at`, `expires_at`, `user_agent`, `ip`. Times are Unix seconds.

## In the app

`cmd/web` wires auth to HTTP:

| File            | Has                                                                                       |
| --------------- | ----------------------------------------------------------------------------------------- |
| `session.go`    | the `__Host-session` cookie, `loadSession` middleware, `currentUser(ctx)`, `requestMeta`, `redirect` |
| `auth.go`       | `GET`/`POST /login`, `GET`/`POST /register`, `POST /logout`                               |
| `auth.templ`    | login and register pages, the `field` component (label, input, error slot)                |

- **Cookie:** `__Host-session`, `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, expires with its session (`MaxAge` = `ExpiresAt - CreatedAt`, so the client clock doesn't matter). The `__Host-` prefix stops subdomains from setting it. Browsers treat `http://localhost` as secure, so dev works without TLS.
- **`loadSession`** runs on page routes and the 404 handler, not on `/static/*` (no database lookups for assets): it authenticates the cookie and puts the user and session in the context. A cookie that no longer works is cleared and the request continues anonymous. Read it anywhere, templates included: `u, sess, ok := currentUser(ctx)`.
- **Forms** post with Datastar (`data-on:submit="@post('/login', {contentType: 'form'})"`) and still work as plain HTML forms without JavaScript. Errors land in the error slots ([web.md](web.md#errors)); success sets the cookie and redirects home.
- **Meta:** `IP` is `RemoteAddr` (the direct peer, a proxy if there is one); `UserAgent` from the header.
- Logged-in users visiting `/login` or `/register` are sent home.

