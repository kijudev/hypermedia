# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth (decided)

Each piece is its own package. The web layer (cookies, middleware, CSRF) comes later.

### pkg/sqlite

- `sqlite.Open(path)` -> `*DB{Write, Read *sql.DB}` on one file.
- Writer: one connection, `BEGIN IMMEDIATE` transactions, so writes queue up instead of failing with "database is locked".
- Reader: a pool of connections.
- Pragmas: `journal_mode=WAL`, `busy_timeout`, `foreign_keys=ON`, `synchronous=NORMAL`.

### pkg/migrate

- Thin wrapper over goose's Provider API.
- Each module embeds its own `migrations/*.sql` and gets its own version table (`goose_auth`, ...).
- `migrate.Up(ctx, db, migrate.Module{Name: "auth", FS: auth.Migrations}, ...)` runs at startup, on the writer.

### pkg/password

- `Hasher` interface: `Hash(pw)`, `Verify(pw, hash) (ok, needsRehash bool, err error)`.
- `Argon2id(Params)`: PHC string (`$argon2id$v=19$m=19456,t=2,p=1$salt$hash`), constant-time compare. Defaults (OWASP): 19 MiB, t=2, p=1, 16-byte salt, 32-byte key; settable from config.
- Rehash on login when stored parameters are outdated.
- `Policy` returns a code, not text:
  - 8 to 256 characters, no composition rules (NIST 800-63B)
  - embedded common-password blocklist
  - must not equal or contain the email's local part
- Dependency: `golang.org/x/crypto`.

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
3. Blocklist source: SecLists top 10k common passwords (MIT, about 80 KB)?
4. Accept `7d` in config durations, or keep Go's `168h`?
5. Does sign-up log the user in straight away?

## Supporting parts (decided)

### pkg/run

- App lifecycle: components with `Run(ctx) error` (HTTP server, job workers, event bus) start together.
- SIGINT/SIGTERM cancels the context; every component gets `SHUTDOWN_TIMEOUT` to stop; the first failure stops the rest.

### Logging

- `slog` setup from config: text in dev, JSON in prod, `LOG_LEVEL`.
- Helper to log errors with their `apperr` kind as a field.
- Request IDs come with the web layer.

### pkg/events

In-memory, asynchronous, typed by Go type.

```go
type UserRegistered struct{ UserID, Email string }

events.Subscribe(bus, func(ctx context.Context, e auth.UserRegistered) error {
	return jobs.Enqueue(ctx, q, mail.Welcome{To: e.Email})
})

events.Publish(ctx, bus, auth.UserRegistered{UserID: u.ID, Email: u.Email})
```

- Each subscriber has its own goroutine and buffered queue; events reach it in publish order.
- Full queue: `Publish` blocks until there's room or its context is cancelled. Nothing is dropped silently.
- Handlers get a context detached from the publisher's (values kept, cancellation not).
- Errors and panics: logged with event type and subscriber, panic recovered, subscriber continues.
- Shutdown: stop accepting, drain queues until the shutdown deadline, log what's left as lost.
- Events are lost on a crash by design: anything that must happen is enqueued as a job by the handler.

### pkg/jobs

Durable queue in SQLite, at-least-once delivery (handlers must be safe to run twice).

```sql
jobs  id TEXT PK (job_...), queue, kind, payload JSON,
      status (pending | running | done | failed), attempts, max_attempts,
      run_at, locked_until, last_error, unique_key UNIQUE NULL, created_at, finished_at
      INDEX(status, queue, run_at)
```

```go
// A job type is a struct with a stable kind name (stored in the DB, so not derived from the Go type name).
type Welcome struct{ To string }
func (Welcome) Kind() string { return "mail.welcome" }

jobs.Handle(q, func(ctx context.Context, j mail.Welcome) error { ... })
jobs.Enqueue(ctx, q, mail.Welcome{To: email}, jobs.Delay(time.Minute), jobs.Unique("welcome:"+id))
q.WithTx(tx).Enqueue(ctx, mail.Welcome{...})       // in the same dbtx transaction as the business write
jobs.Every(q, time.Hour, auth.SweepSessions{})     // recurring
```

- Claim: one `UPDATE ... RETURNING` on the writer sets `running` and `locked_until`.
- Crash recovery: a job whose lock expired is claimable again.
- Failure: retry with exponential backoff plus jitter; `failed` after `max_attempts`.
- Workers: `JOB_WORKERS` goroutines; an enqueue in this process wakes them, otherwise they poll about every second.
- Transactional enqueue (outbox): `q.WithTx(tx).Enqueue(...)` inside a `dbtx` transaction, next to the business write.
- History: done jobs deleted after `JOBS_KEEP_DONE` (7 days), failed after `JOBS_KEEP_FAILED` (30 days), by a recurring cleanup job.
- Migrations ship with the package (`goose_jobs`).

### pkg/mail

- `Mailer` interface: `Send(ctx, Message) error`.
- Console mailer for dev (logs the message); SMTP later.
- Sending goes through a job, never inline in a request.

### pkg/dbtx

Lets services run several repositories in one transaction while repositories stay unaware of it.

```go
// Satisfied by *sql.DB and *sql.Tx.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Runs fn in a transaction: rollback on error or panic, commit otherwise.
type Transactor interface {
	Tx(ctx context.Context, fn func(tx DBTX) error) error
}

// Conn is what a repository embeds: reads go to Read, writes to Write.
// WithTx points both at the transaction.
type Conn struct{ Read, Write DBTX }
func (c Conn) WithTx(tx DBTX) Conn
```

Usage:

```go
// repository
func (r *SQLiteRepo) WithTx(tx dbtx.DBTX) Repository { return &SQLiteRepo{conn: r.conn.WithTx(tx)} }

// service
err := s.db.Tx(ctx, func(tx dbtx.DBTX) error {
	users := s.users.WithTx(tx)
	q := s.jobs.WithTx(tx)

	if err := users.Create(ctx, u); err != nil {
		return err
	}

	return q.Enqueue(ctx, mail.Welcome{To: u.Email})
})

// outside a transaction the repository picks the reader or writer itself
u, err := s.users.ByEmail(ctx, email)
```

- `pkg/sqlite`'s `DB` implements `Transactor` on the writer (`BEGIN IMMEDIATE`) and gives repositories a `dbtx.Conn{Read, Write}`.
- No nested transactions: a service method that opens `Tx` must not call another that opens one; share repository methods instead.
- Jobs enqueued in a transaction are picked up by polling (about a second) since workers can't be woken before the commit.

### Config additions

`LOG_LEVEL`, `SHUTDOWN_TIMEOUT`, `JOB_WORKERS`, `JOBS_KEEP_DONE`, `JOBS_KEEP_FAILED`.

## Build order

1. ~~`pkg/clock`, `pkg/secure` (tokens + IDs)~~ done
2. `pkg/dbtx`, `pkg/sqlite`, `pkg/migrate`
3. Logging, `pkg/run`; `cmd/web` gets graceful shutdown
4. `pkg/events`
5. `pkg/jobs` (with cleanup job)
6. `pkg/mail` (console)
7. `pkg/password`
8. `pkg/auth`: migrations, repository, service; session sweep as a recurring job
9. A `doc/` page per package as each lands; config additions

## Later

- Web layer: cookies, middleware, CSRF, request IDs, error rendering with Datastar
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
- Test helpers in `tests/`: in-memory SQLite with migrations, fake clock
