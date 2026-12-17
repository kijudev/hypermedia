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

| Variable   | Default  | Values           |
| ---------- | -------- | ---------------- |
| `APP_MODE` | `dev`    | `dev`, `prod`    |
| `ADDR`     | `:8080`  | listen address   |
| `DB_PATH`  | `app.db` | SQLite file path |

## Using it

`main` calls `Load()` once and passes the `Config` down. There is no global config.

```go
cfg, err := config.Load() // internal/config
if err != nil {
	log.Fatal(err)
}
```

All problems are reported together, never just the first:

```
config:
APP_MODE: must be one of [dev prod]
SESSION_SECRET: required but not set
```

## Adding a setting

1. Add the field to `Config` in `internal/config/config.go`.
2. Read it in `Load()` with one of the lookups below.
3. Document it in `.env.example` and the table above.

```go
cfg := Config{
	Addr:    env.String("ADDR", ":8080"),
	Workers: env.Int("WORKERS", 4),
	Debug:   env.Bool("DEBUG", false),
	Timeout: env.Duration("TIMEOUT", 5*time.Second),
	Secret:  env.Required("SESSION_SECRET"),
	Mode:    config.OneOf(env, "APP_MODE", Dev, Dev, Prod),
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
| `Parse(e, key, def, fn)`               | any type: supply a `func(string) (T, error)`                                |
| `Must(e, key, fn)`                     | like `Parse`, but required                                                  |
| `e.Err()`                              | all recorded problems joined, or nil                                        |

New types are one parse function. Its error must not include the value, which may be a secret, so wrap parsers like `url.Parse` that echo their input:

```go
baseURL := config.Parse(env, "BASE_URL", defaultURL, func(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err != nil {
		return nil, errors.New("must be a valid URL")
	}

	return u, nil
})
```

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
