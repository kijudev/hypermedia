# Layout

Go + templ + Datastar + SQLite, with a Nix dev shell and `just`.

```
cmd/web/       the app, one flat package main:
  main.go      config, logger, app, then run.Run with the services in order
  app.go       wiring: database, migrations, events, jobs; modules plug in at the bottom
  routes.go    chi routes: middleware, renderer, sessions, handlers
  auth.go      login, register, logout handlers
  views.go     glue to views: layoutData(r), page(rn, view), errorPage
  config.go    settings, grouped by area
  const.go     defaults and limits
pkg/           reusable code; most of the template lives here
  ui/          the component kit and its stylesheets (see ui.md)
  views/       the app's markup and stylesheet, built from ui (see views.md); shared by any cmd/*
tests/         tests, kept outside the source tree
doc/           these docs
```

Rule of thumb: `pkg/` never imports `cmd/`, and no `pkg/` package imports `pkg/views` (the one app-specific package there). If something in `pkg/` needs app details, pass them in.

## Tooling

- `nix develop` (or direnv with `.envrc`) gives Go, gopls, gotools, just and sqlite.
- templ is pinned in `go.mod` as a tool and runs as `go tool templ`, so the generator always matches the library.
- SQLite uses `modernc.org/sqlite` (pure Go, `CGO_ENABLED=0`); `-race` needs cgo, so run it with `CGO_ENABLED=1`.
- Routing uses [chi](https://github.com/go-chi/chi) (`chi.NewRouter` in `cmd/web/routes.go`).
- Migrations use goose as a library (no CLI needed); see [migrate.md](migrate.md).
- Datastar's client is vendored in `pkg/ui/static/datastar.js`; `just datastar` refreshes it from `datastar_version` in the justfile.
- Flakes only see files tracked by git: `git add` new files.

## Recipes

| Command      | Does                                                             |
| ------------ | ---------------------------------------------------------------- |
| `just gen`   | generate Go from `.templ` files                                  |
| `just run`   | generate, then run `cmd/web`                                     |
| `just test`  | generate, then run the tests in `tests/`                         |
| `just dev`   | live reload: regenerate, restart and refresh the browser on save |
| `just build` | build `bin/web`                                                  |
| `just fmt`   | format templ and Go                                              |
| `just tidy`  | `go mod tidy`                                                    |
| `just datastar` | vendor Datastar's client into `pkg/ui` (version from the justfile) |
| `just clean` | remove `bin/`, the database and generated `*_templ.go`           |

## Tests

Tests live in `tests/unit/`, outside the source tree, one file per package, and use only exported APIs. `helpers_test.go` has the shared pieces:

| Helper                            | Gives                                                    |
| --------------------------------- | -------------------------------------------------------- |
| `newDB(t)`                        | a fresh SQLite file in a temp dir, migrations applied    |
| `newClock()`                      | a fake clock at a fixed time                             |
| `quietLog()`                      | a logger that discards output                            |
| `eventually(t, what, tick, cond)` | polls until `cond` holds; `tick` can move the fake clock |

Keep tests minimal: one test per important behaviour, no log assertions unless logging is the behaviour. `go test -race` needs cgo, which the dev shell turns off: run it with `CGO_ENABLED=1`.
