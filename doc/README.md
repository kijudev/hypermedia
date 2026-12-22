# Docs

Each package documents itself in a `README.md` next to its code: what it is for, how to use it and the rules it follows. This folder holds the index and the pages that span packages.

| Page | What it covers |
| ---- | -------------- |
| [layout.md](layout.md) | Directory layout, tooling, `just` recipes |
| [config.md](config.md) | App settings (`cmd/web/config.go`, `pkg/env`): typed settings from the environment and `.env` |
| [`pkg/apperr`](../pkg/apperr/README.md) | Application errors: kinds, user messages, field errors |
| [`pkg/validate`](../pkg/validate/README.md) | Input validation builders, nesting with dot paths |
| [`pkg/clock`](../pkg/clock/README.md) | Current time through an interface; fake clock for tests |
| [`pkg/secure`](../pkg/secure/README.md) | Tokens, prefixed IDs (`usr_...`), Argon2id passwords, policy |
| [`pkg/sqlite`](../pkg/sqlite/README.md) | Writer and reader pools, pragmas, transactions with `WithTx` |
| [`pkg/migrate`](../pkg/migrate/README.md) | Per-module SQL migrations with goose |
| [`pkg/logging`](../pkg/logging/README.md) | slog: TRACE..ERROR, per-module levels, context attributes |
| [`pkg/events`](../pkg/events/README.md) | In-memory async typed events, drain on shutdown |
| [`pkg/jobs`](../pkg/jobs/README.md) | Durable SQLite job queue: retries, schedules, outbox |
| [`pkg/msg`](../pkg/msg/README.md) | What events and jobs share: kinds, handlers, permanent errors |
| [`pkg/mail`](../pkg/mail/README.md) | Mailer interface; console mailer for dev |
| [`pkg/auth`](../pkg/auth/README.md) | Email/password login, server-side sessions, cookie middleware, forms |
| [`pkg/ui`](../pkg/ui/README.md) | Component kit: assets, CSS layers, Datastar helpers, error slots |
| [`pkg/views`](../pkg/views/README.md) | App markup and app.css: page shell, pages, partials; data passed explicitly |
| [`pkg/web`](../pkg/web/README.md) | Middleware, renderer (pages, patches, errors), HTTP server |
| [`pkg/run`](../pkg/run/README.md) | Start services in order, stop in reverse on signal or failure |

[plan.md](plan.md) holds what is decided but not built yet.

Keep them short and up to date with the code: when you change a package's API, update its README in the same commit.
