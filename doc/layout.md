# Layout

Go + templ + Datastar + SQLite, with a Nix dev shell and `just`.

```
cmd/web/       the app, one flat package main:
  main.go      config, logger, app, then run.Run with the services in order
  app.go       wiring: database, migrations, events, jobs; modules plug in at the bottom
  routes.go    chi routes: middleware, renderer, sessions, handlers
  auth.go      login, register, logout handlers
  cli.go       commands: create-admin
  views.go     glue to views: layoutData(r), page(rn, view), errorPage
  config.go    settings, grouped by area
  const.go     defaults and limits
  errors.go    config error messages
pkg/           reusable code; most of the template lives here
  ui/          the component kit and its stylesheets (see ui.md)
  views/       the app's markup and stylesheet, built from ui (see views.md); shared by any cmd/*
tests/         tests, kept outside the source tree
doc/           cross-package docs: index, layout, config, plan; each package has its README.md
```

Rule of thumb: `pkg/` never imports `cmd/`, and no `pkg/` package imports `pkg/views` (the one app-specific package there). If something in `pkg/` needs app details, pass them in.

## Docs

Every package documents itself in a `README.md` next to its code: what it is for, how to use it, the rules it follows. Go files carry no package comments. `doc/` holds only what spans packages: [the index](README.md), this page, [config.md](config.md) and [plan.md](plan.md).

## File roles

Two kinds of packages under `pkg/`:

- **Feature modules** (`auth`, later `posts`, `events`, ...): a feature end to end, from storage to forms, in one flat package. Files are named by **role**, the same in every module, so you always know where to look. A module is a package with a `service.go`.
- **Libraries** (`web`, `sqlite`, `secure`, `ui`, ...): building blocks. `<pkg>.go` holds the main types, `const.go` the constants, `errors.go` the error values, other files are named by topic (`password.go`, `token.go`).

Module files, each only when needed:

| File          | Holds                                                              | Layer imports allowed          |
| ------------- | ------------------------------------------------------------------ | ------------------------------ |
| `README.md`   | the module's docs                                                  | -                              |
| `model.go`    | exported domain types and their enums                              | none                           |
| `const.go`    | tunables, `Default*`, `Field*` form field names                    | none                           |
| `errors.go`   | every error value: user-facing `apperr` values and their messages, exported sentinels, internal ones (`errNotFound`) | none |
| `msg.go`      | events and jobs (`msg.Message` types)                              | none                           |
| `service.go`  | `Options`, `New`, `Service`, use cases, transactions; the interfaces it depends on | `sqlite` (transactions) |
| `repo.go`     | the unexported repository: all SQL                                 | `database/sql`, `sqlite`       |
| `migrate.go`  | the embedded `migrations/` and the exported `migrate.Module`       | `embed`, `migrate`             |
| `http.go`     | `<Part>Options`, middleware, cookies, request helpers              | `net/http`, `web`              |
| `ui.templ`    | feature fragments (forms, lists) built from the kit; never pages, never own CSS | `templ`, `ui`, `web`  |

- **Layer imports** are the ones that tie code to a layer: `database/sql`, `embed`, `net/http`, templ, `migrate`, `sqlite`, `ui`, `web`. Everything else (the standard library, `apperr`, `validate`, `logging`, ...) is free for every role.
- **Errors in every package:** any package (module, library or `cmd/*`) declares its package-level error values (`errors.New`, `fmt.Errorf`, `apperr.*`) in `errors.go`, so one file answers "what can this return, and what do users see?". Errors built inside a function with details (`apperr.Invalid(msg, apperr.Field(...))`) stay where they are. Checked by `TestErrorValuesLiveInErrorsGo`.
- **Splitting:** a role grown too big becomes `<role>_<topic>` (`service_sessions.go`, `ui_account.templ`), sorted next to its role.
- **Constructors:** `New(Options)` builds the module's `Service`; any other part is `New<Part>(<Part>Options)` (`auth.NewWeb(auth.WebOptions{...})`).
- **Enforced:** `tests/unit/layout_test.go` fails on a file whose name is not a role and on a layer import its role doesn't allow. To add a role, add it there and to this table.
- **Tests mirror roles:** `tests/unit/<pkg>_test.go`, split as `<pkg>_<role>_test.go` (`auth_http_test.go`).

## Tooling

- `nix develop` (or direnv with `.envrc`) gives Go, gopls, gotools, just and sqlite.
- templ is pinned in `go.mod` as a tool and runs as `go tool templ`, so the generator always matches the library.
- SQLite uses `modernc.org/sqlite` (pure Go, `CGO_ENABLED=0`); `-race` needs cgo, so run it with `CGO_ENABLED=1`.
- Routing uses [chi](https://github.com/go-chi/chi) (`chi.NewRouter` in `cmd/web/routes.go`).
- Migrations use goose as a library (no CLI needed); see [migrate](../pkg/migrate/README.md).
- Datastar's client is vendored in `pkg/ui/static/datastar.js`; `just datastar` refreshes it from `datastar_version` in the justfile.
- Flakes only see files tracked by git: `git add` new files.

## Recipes

| Command      | Does                                                             |
| ------------ | ---------------------------------------------------------------- |
| `just gen`   | generate Go from `.templ` files                                  |
| `just run`   | generate, then run `cmd/web`                                     |
| `just create-admin email [name]` | create the first admin (prints a generated password) or promote a user |
| `just test`  | generate, then run the tests in `tests/`                         |
| `just dev`   | live reload: regenerate, restart and refresh the browser on save |
| `just build` | build `bin/web`                                                  |
| `just fmt`   | format templ and Go                                              |
| `just tidy`  | `go mod tidy`                                                    |
| `just datastar` | vendor Datastar's client into `pkg/ui` (version from the justfile) |
| `just clean` | remove `bin/`, the database and generated `*_templ.go`           |

## Tests

Tests live in `tests/unit/`, outside the source tree, one file per package (split by role: `auth_http_test.go`), and use only exported APIs. `helpers_test.go` has the shared pieces:

| Helper                            | Gives                                                    |
| --------------------------------- | -------------------------------------------------------- |
| `newDB(t)`                        | a fresh SQLite file in a temp dir, migrations applied    |
| `newClock()`                      | a fake clock at a fixed time                             |
| `quietLog()`                      | a logger that discards output                            |
| `eventually(t, what, tick, cond)` | polls until `cond` holds; `tick` can move the fake clock |

Keep tests minimal: one test per important behaviour, no log assertions unless logging is the behaviour. `go test -race` needs cgo, which the dev shell turns off: run it with `CGO_ENABLED=1`.
