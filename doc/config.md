# Config

Settings come from environment variables, with `.env` as a fallback. Two packages:

- `pkg/config` - generic: `.env` parsing and typed lookups that collect errors.
- `internal/config` - this app's `Config` struct and `Load()`.

## Files and precedence

- `.env` - real values, gitignored.
- `.env.example` - committed; documents every variable. Add new variables here.
- A variable set in the real environment wins over `.env`.
- An empty value (`KEY=`) counts as unset, so the default applies.

## Variables

| Variable           | Default                       | Values                                                                   |
| ------------------ | ----------------------------- | ------------------------------------------------------------------------ |
| `APP_MODE`         | `dev`                         | `dev`, `prod`                                                            |
| `SERVER_ADDR`      | `:8080`                       | listen address                                                           |
| `DB_PATH`          | `app.db`                      | SQLite file path                                                         |
| `LOG_LEVEL`        | `info`                        | `trace` to `error`, plus `module=level` pairs ([logging.md](logging.md)) |
| `LOG_FORMAT`       | `pretty` (dev), `json` (prod) | `pretty`, `text`, `json`                                                 |
| `LOG_SOURCE`       | `true` (dev), `false` (prod)  | add file:line to log lines                                               |
| `SHUTDOWN_TIMEOUT` | `10s`                         | time running work gets to finish on shutdown                             |
| `JOB_WORKERS`      | `4`                           | jobs running at once ([jobs.md](jobs.md))                                |
| `JOBS_KEEP_DONE`   | `168h`                        | how long done jobs stay in the table                                     |
| `JOBS_KEEP_FAILED` | `720h`                        | how long failed jobs stay in the table                                   |

## Using it

`main` calls `Load()` once and passes the `Config` down. There is no global config.

```go
cfg, err := config.Load() // internal/config
if err != nil {
	log.Fatal(err)
}
```

All problems are reported together, never just the first. A broken config is the operator's problem, never a user's, so `Err()` returns an `apperr.Internal("invalid configuration")` wrapping every problem (see [apperr.md](apperr.md)):

```
internal: invalid configuration: APP_MODE: must be one of [dev prod]
SESSION_SECRET: is required
```

Each problem is `"KEY: <error>"` around a sentinel from `pkg/config/errors.go`, so `errors.Is(err, config.ErrRequired)` works:

| Error         | Text                                |
| ------------- | ----------------------------------- |
| `ErrRequired` | is required                         |
| `ErrOneOf`    | must be one of [allowed values]     |
| `ErrInt`      | must be an integer                  |
| `ErrBool`     | must be true or false               |
| `ErrDuration` | must be a duration like 5s or 1m30s |
| `ErrURL`      | must be a valid URL                 |

`.env` syntax errors stay plain errors (see below): they are about the file, not a setting.

## Adding a setting

1. Add the field to `Config` in `internal/config/config.go`.
2. Read it in `Load()` with one of the lookups below.
3. Document it in `.env.example` and the table above.

```go
cfg := Config{
	ServerAddr: env.String("SERVER_ADDR", ":8080"),
	Workers:    env.Int("WORKERS", 4),
	Debug:      env.Bool("DEBUG", false),
	Timeout:    env.Duration("TIMEOUT", 5*time.Second),
	Secret:     env.Required("SESSION_SECRET"),
	AppMode:    config.OneOf(env, "APP_MODE", AppModeDev, AppModeDev, AppModeProd),
}
```

## pkg/config API

| Function                               | Behaviour                                                                   |
| -------------------------------------- | --------------------------------------------------------------------------- |
| `FromOS(files...)`                     | real env first, then `.env` files (later files win); missing files are fine |
| `FromMap(map)` / `New(lookup)`         | fixed values or any lookup, for tests                                       |
| `e.String/Int/Bool/Duration(key, def)` | typed value or `def` when unset                                             |
| `e.Required(key)`                      | string that must be set                                                     |
| `OneOf(e, key, def, allowed...)`       | value from a fixed set; works with named string types                       |
| `Parse(e, key, def, fail, fn)`         | any type: `fn` is a `func(string) (T, error)`; `fail` is recorded on error  |
| `Must(e, key, fail, fn)`               | like `Parse`, but required                                                  |
| `e.Err()`                              | all problems wrapped in one `apperr.Internal`, or nil                       |

## Custom types

`Parse` takes the error to record and drops the parser's own error, since parsers like `url.Parse` echo the value, which may be a secret. So standard parsers can be passed directly:

```go
baseURL := config.Parse(env, "BASE_URL", defaultURL, config.ErrURL, url.ParseRequestURI)
```

For a new kind of problem, add a sentinel to `errors.go` (or pass your own `errors.New`). Its text must not include the value.

## .env syntax

```sh
# comment
export KEY=value          # optional export prefix; " #" starts a comment
PLAIN=some text           # unquoted, trimmed
LITERAL='no $escapes # here'
QUOTED="line\nnext \"q\"" # \n \t \" \\ escapes
EMPTY=
```

No `${VAR}` expansion and no multi-line values. Parse errors name the file and line: `.env:3: D: unterminated double quote`.
