# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth web layer (decided)

`pkg/auth` is built ([auth.md](auth.md)); what's left is wiring it to HTTP:

- Cookie `__Host-session`: HttpOnly, Secure, SameSite=Lax, Path=/; holds the token from `Register`/`Login`/`ChangePassword`.
- Middleware calls `auth.Authenticate` and puts the current user and session into the request context.
- `auth.Meta.IP` needs a decision on the client IP (behind a proxy, see [web.md](web.md)).
- CSRF is already on (`http.CrossOriginProtection`).

Scope stays core: no password reset, email verification or login throttling yet.

## Build order

1. ~~`pkg/clock`, `pkg/secure` (tokens + IDs)~~ done
2. ~~`pkg/dbtx`, `pkg/sqlite`, `pkg/migrate`~~ done
3. ~~Logging, `pkg/run`; `cmd/web` gets graceful shutdown~~ done
4. ~~`pkg/events`~~ done
5. ~~`pkg/jobs` (with cleanup job)~~ done
6. ~~`pkg/mail` (console)~~ done ([mail.md](mail.md))
7. ~~Passwords, in `pkg/secure`~~ done ([secure.md](secure.md))
8. ~~`pkg/auth`: migrations, repository, service; session sweep as a recurring job~~ done ([auth.md](auth.md))
9. Auth web layer: session cookie, current-user middleware, pages

## Later

- Web layer: cookies, error rendering with Datastar (middleware, CSRF and request IDs are done: [web.md](web.md))
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
