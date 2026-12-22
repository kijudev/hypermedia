# AGENTS.md

Go web app template: Go + templ + Datastar + SQLite, Nix flake dev shell, `just` for tasks.

## Start here

Read [doc/README.md](doc/README.md) first. It indexes the docs: every package has a short `README.md` next to its code, and `doc/` holds the pages that span packages (layout, config, plan). Check a package's README before using or changing it.

## Layout

- `cmd/web/` - the app, one flat `package main`: `main.go` (what runs in which order, via `run.Run`), `app.go` (wiring; modules plug in at the bottom: migrations, handlers), `routes.go` (chi routes), `config.go` (settings), `views.go` (layout data for views)
- `pkg/ui/` - the component kit: templ components, its stylesheets (`static/css/`, tokens in `tokens.css`), vendored Datastar (pkg/ui/README.md)
- `pkg/views/` - all app pages in one `package views` (pages, partials, layout, error page; feature fragments like `auth.LoginForm` come from their module) and the app's `app.css`; views get data as explicit params, never from ctx (pkg/views/README.md)
- `pkg/` - reusable code; most of the template lives here; never imports `cmd/`, and only `cmd/` imports `pkg/views`
- Feature modules (`pkg/auth`, ...) are one flat package with files named by role: `README.md`, `model.go`, `const.go`, `errors.go`, `msg.go`, `service.go`, `repo.go`, `migrate.go`, `http.go`, `ui.templ`, split as `<role>_<topic>`; each role may import only its layers, checked by `tests/unit/layout_test.go` (doc/layout.md#file-roles). Libraries (`web`, `ui`, ...) use `<pkg>.go` + topic files.
- `tests/` - tests, outside the source tree
- `doc/` - docs that span packages; package docs are each package's `README.md`

## Commands

Run inside the dev shell (`nix develop`, or direnv).

- `just gen` - generate templ code (`*_templ.go` is gitignored; generate before `go vet`/`go build`)
- `just run` / `just dev` - run / live reload
- `just test` - tests in `tests/unit` (exported APIs only; add one when changing behaviour)
- `just build`, `just fmt`, `just tidy`, `just clean`

## Conventions

- Minimal dependencies: prefer a small piece of own code in `pkg/` over a library.
- Explicit over magic: no reflection-driven config, no globals; pass dependencies down from `main`.
- A package's constructor takes one `Options` struct holding its dependencies (DB, logger, clock) and settings: `jobs.New(jobs.Options{DB: db, Logger: ...})`. The app's `Config` holds plain values and never embeds a package's `Options`; wiring copies them over.
- Every package declares its error values (`errors.New`, `fmt.Errorf`, `apperr.*` at package level) in `errors.go` (checked by a test). Errors that can reach a user are `*apperr.Error` (see pkg/apperr/README.md). Kinds map to HTTP only in `web.Status`; handlers write responses through `web.Renderer` and pass it any error (`rn.Error`, pkg/web/README.md); form handlers use `formError(...)` so posts without JS get their form back. Field error codes are constants (`validate.Code*`), with English text in `web.FieldMessage`.
- Database: modules take the `*sqlite.DB`; their repositories are unexported, hold a `sqlite.Conn` and have `WithTx`; services own transactions via `db.Tx` (pkg/sqlite/README.md). Each module embeds its own goose migrations and exports them as a named `migrate.Module` (pkg/migrate/README.md).
- Logging: services get `logging.Module(logger, "name")` in their constructor and always use the `*Context` methods (request attributes travel in ctx); `logging.Trace` for TRACE; errors via `logging.Err(err)`; never log secrets (pkg/logging/README.md). Long-running parts implement `run.Service` (`Start(ctx) error`, `Shutdown(ctx) error`, pkg/run/README.md); `main.go` lists them after what they use, `run.Run` starts them in order and shuts them down in reverse, sharing one `ShutdownTimeout`. A service that fails while running calls `fail(err)` (`context.WithCancelCause`) to trigger shutdown.
- Events and jobs are `msg.Message`s with a stable `Kind()` (`module.snake_case`); both register with `Handle(x, "name", fn)` (pkg/msg/README.md).
- Events (`pkg/events`) are in-memory and lost on a crash: handlers for important work only enqueue a job (pkg/events/README.md).
- Jobs (`pkg/jobs`) run at least once: handlers must be safe to repeat; job kinds are stable strings; enqueue with `WithTx` next to the business write (pkg/jobs/README.md).
- Validate input with `pkg/validate` (pkg/validate/README.md); field names are dot paths (`items.0.name`). Field errors are codes + params (JSON-friendly), never text.
- Messages for config and parse errors never include the value (it may be a secret).
- Pure modern CSS, no Tailwind: the kit's `pkg/ui/static/css/` (`tokens.css` first, then reset, base and one file per component; layers `ui.tokens`, `ui.reset`, `ui.base`, `ui.components`) and the app's `pkg/views/static/app.css` (layer `app`, wins). Every color, space, radius, border, shadow, size and duration is a token in `tokens.css`; other CSS uses only `var(--...)`, and the app restyles the kit by overriding tokens. A new component gets its own CSS file, listed in `stylesheets` (`pkg/ui/ui.go`). Components and Datastar helpers come from `pkg/ui` (pkg/ui/README.md); a new component gets a section in the gallery (`/dev/ui`, dev mode); Datastar is vendored (`just datastar`).
- Comments: few. No package comments (the package's `README.md` documents it); otherwise only for what the code can't say: why, tricky behaviour, ordering traps, security reasons, units. No comments restating a name or signature.
- Writing: use "-", never em or en dashes.
- No magic numbers: tunable values, sizes, timeouts and defaults are named constants in the package's `const.go` (defaults other packages need are exported as `Default*`); enum values stay next to their type.
- Go style: leave a blank line after `if`/`for` blocks, before `defer` and before the final `return`.
- When changing a package's API, update its `README.md` in the same change.

## Working with the user

- Design is done step by step: for any new piece of architecture, propose 2-3 options with trade-offs and ask before implementing.
- Flakes only see git-tracked files; new files need `git add`.
