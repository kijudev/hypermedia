# Docs

Short guides to the template's building blocks. Each page covers what a package is for, how to use it and the rules it follows.

| Page                       | Package                         | What it covers                                                |
| -------------------------- | ------------------------------- | ------------------------------------------------------------- |
| [layout.md](layout.md)     | -                               | Directory layout, tooling, `just` recipes                     |
| [config.md](config.md)     | `pkg/env`, `cmd/web/config.go`  | Typed settings from the environment and `.env`                |
| [apperr.md](apperr.md)     | `pkg/apperr`                    | Application errors: kinds, user messages, field errors        |
| [validate.md](validate.md) | `pkg/validate`                  | Input validation builders, nesting with dot paths             |
| [clock.md](clock.md)       | `pkg/clock`                     | Current time through an interface; fake clock for tests       |
| [secure.md](secure.md)     | `pkg/secure`                    | Tokens, prefixed IDs (`usr_...`), Argon2id passwords, policy  |
| [sqlite.md](sqlite.md)     | `pkg/sqlite`                    | Writer and reader pools, pragmas, transactions with `WithTx`  |
| [migrate.md](migrate.md)   | `pkg/migrate`                   | Per-module SQL migrations with goose                          |
| [logging.md](logging.md)   | `pkg/logging`                   | slog: TRACE..ERROR, per-module levels, context attributes     |
| [events.md](events.md)     | `pkg/events`                    | In-memory async typed events, drain on shutdown               |
| [jobs.md](jobs.md)         | `pkg/jobs`                      | Durable SQLite job queue: retries, schedules, outbox          |
| [msg.md](msg.md)           | `pkg/msg`                       | What events and jobs share: kinds, handlers, permanent errors |
| [mail.md](mail.md)         | `pkg/mail`                      | Mailer interface; console mailer for dev                      |
| [auth.md](auth.md)         | `pkg/auth`, `pkg/auth/authweb`  | Email/password login, server-side sessions, cookie middleware |
| [ui.md](ui.md)             | `pkg/ui`                        | Component kit: assets, CSS layers, Datastar helpers, error slots |
| [views.md](views.md)       | `pkg/views`                     | App markup and app.css: page shell, pages, partials; data passed explicitly |
| [web.md](web.md)           | `pkg/web`                       | Middleware, renderer (pages, patches, errors), HTTP server    |
| [run.md](run.md)           | `pkg/run`                       | Start services in order, stop in reverse on signal or failure |

[plan.md](plan.md) holds what is decided but not built yet.

Keep these pages short and up to date with the code: when you change a package's API, update its page in the same commit.
