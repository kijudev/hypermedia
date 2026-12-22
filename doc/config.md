# Config

Settings come from environment variables, with `.env` as a fallback. Two packages:

- `pkg/env` - generic: `.env` parsing and typed lookups that collect errors.
- `cmd/web/config.go` - this app's `Config` and `loadConfig()`.

## Files and precedence

- `.env` - real values, gitignored.
- `.env.example` - committed; documents every variable. Add new variables here.
- A variable set in the real environment wins over `.env`.
- An empty value (`KEY=`) counts as unset, so the default applies.

## Variables

| Variable           | Default                       | Values                                                                   |
| ------------------ | ----------------------------- | ------------------------------------------------------------------------ |
| `APP_MODE`         | `dev`                         | `dev`, `prod`                                                            |
| `SHUTDOWN_TIMEOUT` | `10s`                         | time running work gets to finish on shutdown                             |
| `SECRET_KEY`       | random per start (dev only)   | at least 32 bytes, signs cookies (flash); **required in prod**. Make one: `openssl rand -base64 48` |
| `SERVER_ADDR`      | `:8080`                       | listen address                                                           |
| `DB_PATH`          | `app.db`                      | SQLite file path                                                         |
| `LOG_LEVEL`        | `info`                        | `trace` to `error`, plus `module=level` pairs ([logging](../pkg/logging/README.md)) |
| `LOG_FORMAT`       | `pretty` (dev), `json` (prod) | `pretty`, `text`, `json`                                                 |
| `LOG_SOURCE`       | `true` (dev), `false` (prod)  | add file:line to log lines                                               |
| `JOBS_WORKERS`     | `4`                           | jobs running at once ([jobs](../pkg/jobs/README.md))                                |
| `JOBS_KEEP_DONE`   | `168h`                        | how long done jobs stay in the table                                     |
| `JOBS_KEEP_FAILED` | `720h`                        | how long failed jobs stay in the table                                   |
| `SESSION_IDLE_TIMEOUT` | `168h`                    | a session unused this long ends ([auth](../pkg/auth/README.md))                     |
| `SESSION_MAX_AGE`  | `720h`                        | a session ends this long after login                                     |
| `ARGON2_MEMORY`    | `19456`                       | Argon2id memory in KiB ([secure](../pkg/secure/README.md))                          |
| `ARGON2_TIME`      | `2`                           | Argon2id passes                                                          |
| `ARGON2_THREADS`   | `1`                           | Argon2id parallelism, 1 to 255                                           |

## Shape

Settings are grouped by area. Groups are plain values owned by the config, never a package's `Options`: wiring copies them into `jobs.Options`, `logging.Options` and so on, next to the dependencies (DB, logger). Fields may use a package's value types (`logging.Levels`, `logging.Format`) so bad values are reported at load time with everything else.

```go
type Config struct {
	Mode            AppMode
	ShutdownTimeout time.Duration
	Server          ServerConfig // Addr
	DB              DBConfig     // Path
	Log             LogConfig    // Levels, Format, Source
	Jobs            JobsConfig   // Workers, KeepDone, KeepFailed
	Auth            AuthConfig   // session timeouts, Argon2 parameters
}
```

`main` calls `loadConfig()` once and passes the `Config` down. There is no global config. Defaults owned by a package come from it (`jobs.DefaultWorkers`); app-only defaults live in `cmd/web/const.go` (`defaultShutdownTimeout`).

## Errors

All problems are reported together, never just the first. A broken config is the operator's problem, never a user's, so `Err()` returns an `apperr.Internal("invalid configuration")` wrapping every problem (see [apperr](../pkg/apperr/README.md)):

```
internal: invalid configuration: APP_MODE: must be one of [dev prod]
JOBS_WORKERS: must be an integer
```

Each problem is `"KEY: <error>"` around a sentinel from `pkg/env/errors.go`, so `errors.Is(err, env.ErrRequired)` works:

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

1. Add the field to its group in `cmd/web/config.go` (or a new group with its own `loadX` function).
2. Read it in `loadConfig()` or the group's loader with one of the lookups below.
3. Document it in `.env.example` and the table above.

```go
func loadMail(src *env.Source) Mail {
	return Mail{
		From:    src.Required("MAIL_FROM"),
		Port:    src.Int("MAIL_PORT", defaultMailPort),
		TLS:     src.Bool("MAIL_TLS", true),
		Timeout: src.Duration("MAIL_TIMEOUT", defaultMailTimeout),
		Mode:    env.OneOf(src, "MAIL_MODE", MailConsole, MailConsole, MailSMTP),
	}
}
```

## pkg/env API

| Function                                 | Behaviour                                                                   |
| ---------------------------------------- | --------------------------------------------------------------------------- |
| `env.FromOS(files...)`                   | real env first, then `.env` files (later files win); missing files are fine |
| `env.FromMap(map)` / `env.New(lookup)`   | fixed values or any lookup, for tests                                       |
| `src.String/Int/Bool/Duration(key, def)` | typed value or `def` when unset                                             |
| `src.Required(key)`                      | string that must be set                                                     |
| `env.OneOf(src, key, def, allowed...)`   | value from a fixed set; works with named string types                       |
| `env.Parse(src, key, def, fail, fn)`     | any type: `fn` is a `func(string) (T, error)`; `fail` is recorded on error  |
| `env.Must(src, key, fail, fn)`           | like `Parse`, but required                                                  |
| `src.Err()`                              | all problems wrapped in one `apperr.Internal`, or nil                       |

`src` is the `*env.Source` returned by `FromOS`.

## Custom types

`Parse` takes the error to record and drops the parser's own error, since parsers like `url.Parse` echo the value, which may be a secret. So standard parsers can be passed directly:

```go
baseURL := env.Parse(src, "BASE_URL", defaultURL, env.ErrURL, url.ParseRequestURI)
```

For a new kind of problem, add a sentinel to `pkg/env/errors.go` (or pass your own `errors.New`). Its text must not include the value.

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
