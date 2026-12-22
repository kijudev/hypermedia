# logging

`pkg/logging` sets up `log/slog` with:

- levels `TRACE`, `DEBUG`, `INFO`, `WARN`, `ERROR`
- a level per module (`LOG_LEVEL=info,jobs=debug`)
- attributes carried in the context (request ID, user), added to every log line
- output as aligned coloured text (dev), logfmt text, or JSON (prod)
- optional file:line on every record

## Setup

`cmd/web` builds one logger from config and sets it as the default:

```go
logger := logging.New(logging.Options{Levels: cfg.Log.Levels, Format: cfg.Log.Format, Source: cfg.Log.Source}) // Out defaults to stderr
slog.SetDefault(logger) // only for libraries and the standard log package
```

| Variable     | Default                       | Values                                                               |
| ------------ | ----------------------------- | -------------------------------------------------------------------- |
| `LOG_LEVEL`  | `info`                        | `trace`, `debug`, `info`, `warn`, `error`, plus `module=level` pairs |
| `LOG_FORMAT` | `pretty` (dev), `json` (prod) | `pretty`, `text`, `json`                                             |
| `LOG_SOURCE` | `true` (dev), `false` (prod)  | add file:line                                                        |

## In a service

A service gets its logger in the constructor, scoped to its module, and always logs with the `*Context` methods:

```go
// wiring (cmd/web/app.go)
svc := auth.New(auth.Options{DB: db, Passwords: pw, Logger: logging.Module(logger, "auth")})

// service
func (s *Service) Login(ctx context.Context, email, pw string) (...) {
	s.log.DebugContext(ctx, "login attempt")
	...
	s.log.InfoContext(ctx, "login", "user", u.ID)
}
```

`logging.Module(l, name)` adds `module=name`. That attribute picks the module's level and fills the module column in pretty output.

`TRACE` has no slog method; use the helper (source still points at your line):

```go
logging.Trace(ctx, s.log, "query", "sql", q)
```

## Context attributes

Code that handles a request adds attributes once; every `*Context` log call below it includes them, whatever logger it uses:

```go
ctx = logging.WithAttrs(ctx, "request_id", id) // e.g. in HTTP middleware
s.log.InfoContext(ctx, "login")                 // ... request_id=7f3a
```

Calls without `Context` (`s.log.Info`) don't see them; that is why services always use the `*Context` methods.

A logger opened with `WithGroup` puts context attributes inside that group. Avoid groups in app code; use `logging.Err` and plain attributes.

## Errors

`logging.Err(err)` adds an `error` group with the message and the [apperr](../apperr/README.md) kind:

```go
s.log.ErrorContext(ctx, "create user", logging.Err(err))
// error.msg="conflict: ..." error.kind=conflict
```

Errors that aren't `*apperr.Error` show `kind=internal`.

## Output

Pretty (dev; colours only on a terminal and when `NO_COLOR` is unset):

```
13:37:01.018 INFO  auth login user=usr_hd7x... request_id=7f3a  service.go:42
```

JSON (prod):

```json
{"time":"...","level":"INFO","msg":"login","module":"auth","user":"usr_hd7x...","request_id":"7f3a"}
```

## Levels

| Level   | For                                                     |
| ------- | ------------------------------------------------------- |
| `TRACE` | very chatty detail: SQL, each job poll, each event      |
| `DEBUG` | decisions and values useful when investigating          |
| `INFO`  | things that happened: started, logged in, job finished  |
| `WARN`  | unexpected but handled: retrying, slow query, bad input |
| `ERROR` | failed and needs attention                              |

## Conventions

- Messages are short and constant (`"create user"`); details go in attributes, so logs group by message.
- Never log secrets: tokens, passwords, password hashes, session cookies.
- Don't log and return the same error: return it, and let the layer that handles it log it once.
