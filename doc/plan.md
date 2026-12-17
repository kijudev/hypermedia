# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth (decided)

Each piece is its own package; password hashing and policy live in `pkg/secure` (`secure.Passwords`, `CheckPassword`). The web layer (cookies, middleware, CSRF) comes later.

### pkg/auth

One package: types, service, repository interface, SQLite repository, migrations. Sessions live here (login-only, no generic data bag).

```
auth.go      User, Session, Meta{UserAgent, IP}
service.go   Service
repo.go      Repository interface (small methods + WithTx; the service owns transactions via dbtx)
sqlite.go    SQLiteRepo(read, write)
errors.go
migrations/00001_users.sql, 00002_sessions.sql
```

Schema (times as Unix seconds):

```sql
users     id TEXT PK (usr_...), email TEXT UNIQUE, password_hash TEXT, created_at, updated_at
sessions  id TEXT PK (ses_...), token_hash BLOB UNIQUE, user_id -> users ON DELETE CASCADE,
          created_at, last_seen_at, expires_at, user_agent, ip
          INDEX(user_id), INDEX(expires_at)
```

Sessions:

- Cookie holds a 32-byte random token; the database stores only its SHA-256.
- Idle timeout + absolute timeout from config; `last_seen_at` written at most about once an hour.
- Expired sessions are deleted when seen, plus a recurring job (`auth.sweep_sessions`) registered by the app, so `auth` doesn't depend on `jobs`.

Service:

| Method                                        | Behaviour                                                                   |
| --------------------------------------------- | --------------------------------------------------------------------------- |
| `Register(ctx, email, pw, meta)`              | validate, hash, create user, log in -> `(User, token)`                      |
| `Login(ctx, email, pw, meta)`                 | one error for unknown email and wrong password; dummy hash on unknown email |
| `Authenticate(ctx, token)`                    | session by token hash, check both timeouts, touch                           |
| `Logout(ctx, token)`                          | delete that session                                                         |
| `ChangePassword(ctx, sess, current, new)`     | one `dbtx` transaction: new hash, delete other sessions, rotate -> token    |
| `Sessions(ctx, userID)`                       | list for "my sessions"                                                      |
| `RevokeSession(ctx, userID, sessionID)`       | log out one session                                                         |
| `RevokeOtherSessions(ctx, userID, sessionID)` | log out all but the current one                                             |

- Email: trimmed, lowercased, unique. Register says "email already registered"; login only "invalid email or password".
- Errors are `apperr`: `Invalid` with field codes, `Unauthorized` for failed login.
- Time comes from an injected clock.

Scope: core only. Not yet: password reset, email verification, login throttling.

### Config

`SESSION_IDLE_TIMEOUT=168h`, `SESSION_MAX_AGE=720h`, `ARGON2_MEMORY`, `ARGON2_TIME`, `ARGON2_THREADS`.

### Web layer (later)

- Cookie `__Host-session`: HttpOnly, Secure, SameSite=Lax, Path=/.
- CSRF: Go's `http.CrossOriginProtection`.
- Middleware puts the current user into the request context.

### Open questions

1. Public `ses_...` ID next to the token hash, so the sessions list never exposes the hash?
2. Email taken: `Invalid` with field `email: taken` (shown next to the input) or `Conflict`?
3. ~~Blocklist source~~ SecLists 10k, filtered to 8+ characters (about 19 KB), see [secure.md](secure.md)
4. Accept `7d` in config durations, or keep Go's `168h`?
5. Does sign-up log the user in straight away?

## Build order

1. ~~`pkg/clock`, `pkg/secure` (tokens + IDs)~~ done
2. ~~`pkg/dbtx`, `pkg/sqlite`, `pkg/migrate`~~ done
3. ~~Logging, `pkg/run`; `cmd/web` gets graceful shutdown~~ done
4. ~~`pkg/events`~~ done
5. ~~`pkg/jobs` (with cleanup job)~~ done
6. ~~`pkg/mail` (console)~~ done ([mail.md](mail.md))
7. ~~Passwords, in `pkg/secure`~~ done ([secure.md](secure.md))
8. `pkg/auth`: migrations, repository, service; session sweep as a recurring job
9. A `doc/` page per package as each lands; config additions

## Later

- Web layer: cookies, error rendering with Datastar (middleware, CSRF and request IDs are done: [web.md](web.md))
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
