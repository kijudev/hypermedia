# Layout

Go + templ + Datastar + SQLite, with a Nix dev shell and `just`.

```
cmd/<app>/     one directory per binary; main only loads config, builds the logger and runs internal/app
internal/      code specific to this app:
  app/         wiring: database, migrations, events, jobs, modules, HTTP server (modules.go is where modules plug in)
  config/      settings, grouped by area
  web/         HTTP handlers and templ views
pkg/           reusable code with no app knowledge; most of the template lives here
tests/         tests, kept outside the source tree
doc/           these docs
```

Rule of thumb: `pkg/` never imports `internal/`. If something in `pkg/` needs app details, pass them in.

## Tooling

- `nix develop` (or direnv with `.envrc`) gives Go, gopls, gotools, just and sqlite.
- templ is pinned in `go.mod` as a tool and runs as `go tool templ`, so the generator always matches the library.
- SQLite uses `modernc.org/sqlite` (pure Go, `CGO_ENABLED=0`); `-race` needs cgo, so it is not available in the dev shell.
- Migrations use goose as a library (no CLI needed); see [migrate.md](migrate.md).
- Datastar's client loads from the jsDelivr CDN in `internal/web/index.templ`.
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
| `just clean` | remove `bin/`, the database and generated `*_templ.go`           |

## Tests

Tests live in `tests/unit/`, outside the source tree, one file per package, and use only exported APIs. `helpers_test.go` has the shared pieces:

| Helper                            | Gives                                                    |
| --------------------------------- | -------------------------------------------------------- |
| `newDB(t)`                        | a fresh SQLite file in a temp dir, migrations applied    |
| `newClock()`                      | a fake clock at a fixed time                             |
| `quietLog()`                      | a logger that discards output                            |
| `eventually(t, what, tick, cond)` | polls until `cond` holds; `tick` can move the fake clock |
| `runInBackground(t, fn)`          | runs a component; the returned `stop` cancels and waits  |

Keep tests minimal: one test per important behaviour, no log assertions unless logging is the behaviour. `go test -race` needs cgo, which the dev shell turns off.
