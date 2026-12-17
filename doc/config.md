# Config

Settings come from environment variables, with `.env` as a fallback. Two packages:

- `pkg/config` - generic: `.env` parsing and typed lookups that collect errors as `apperr` field errors.
- `internal/config` - this app's `Config` struct and `Load()`.

## Files and precedence

- `.env` - real values, gitignored.
- `.env.example` - committed; documents every variable. Add new variables here.
- A variable set in the real environment wins over `.env`.
- An empty value (`KEY=`) counts as unset, so the default applies.

## Variables

| Variable      | Default  | Values           |
| ------------- | -------- | ---------------- |
| `APP_MODE`    | `dev`    | `dev`, `prod`    |
| `SERVER_ADDR` | `:8080`  | listen address   |
| `DB_PATH`     | `app.db` | SQLite file path |

## Using it

`main` calls `Load()` once and passes the `Config` down. There is no global config.

```go
cfg, err := config.Load() // internal/config
if err != nil {
	log.Fatal(err)
}
```

All problems are reported together, never just the first, as one `*apperr.Error` of `KindInvalid` (see [apperr.md](apperr.md)). Each bad variable is a `FieldError` whose `Field` is the variable name; `Message` lists them readably:

```
invalid: invalid configuration:
  APP_MODE: must be one of [dev prod]
  SESSION_SECRET: required but not set [APP_MODE:one_of, SESSION_SECRET:required]
```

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
| `Parse(e, key, def, fn)`               | any type: supply a `func(string) (T, error)`                                |
| `Must(e, key, fn)`                     | like `Parse`, but required                                                  |
| `e.Err()`                              | all problems as one `*apperr.Error` (`KindInvalid`), or nil                 |
| `Fail(code, params...)`                | how a custom parser reports a problem                                       |

## Errors

Codes and their English text live in one place, `pkg/config/errors.go`:

| Code       | Params    | Text                                  |
| ---------- | --------- | ------------------------------------- |
| `required` |           | required but not set                  |
| `int`      |           | must be an integer                    |
| `bool`     |           | must be true or false                 |
| `duration` |           | must be a duration like 5s or 1m30s   |
| `one_of`   | `allowed` | must be one of {allowed}              |
| `invalid`  |           | is invalid                            |

A code without text reads as `is invalid (code)`. To give a new code text, add it to the constants and the `messages` map in `errors.go`.

New types are one parse function that reports problems with `Fail`. Any other error becomes `invalid` and its text is dropped, since parsers like `url.Parse` echo the value, which may be a secret. For the same reason, never put the value in params.

```go
baseURL := config.Parse(env, "BASE_URL", defaultURL, func(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err != nil {
		return nil, config.Fail("url")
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
