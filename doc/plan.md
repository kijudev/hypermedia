# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth web layer

Cookie, current-user middleware, login, register and logout are built ([auth.md](auth.md#in-the-app)). Still to do:

- Account page: change password, "my sessions" with revoke one / revoke others (guard it with `sessions.RequireUser`, [auth.md](auth.md#http-pkgauthauthweb)).
- Client IP behind a proxy: a trusted-proxy setting; `Meta.IP` is `RemoteAddr` for now.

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
9. Auth web layer: ~~session cookie, current-user middleware, login/register~~ done; account page next

## Later

- Web layer: cookies (middleware, CSRF, request IDs and error rendering are done: [web.md](web.md))
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
