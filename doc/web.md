# web

`pkg/web` is HTTP middleware that knows nothing about the app. Each one is a plain `func(http.Handler) http.Handler`, so it works with chi's `r.Use` and with `net/http`.

```go
router.Use(
	web.RequestID,        // first, so every log line below carries request_id
	web.AccessLog(log),   // sees the status Recover writes
	web.Recover(log),
	http.NewCrossOriginProtection().Handler, // CSRF, from the standard library
	web.SecureHeaders,
	web.MaxBody(web.DefaultMaxBody),
)
```

Order matters: outer ones wrap inner ones. `RequestID` goes first so the access line and any panic log have the ID; `AccessLog` sits outside `Recover` so it logs the 500 that `Recover` writes.

## Middleware

| Middleware         | Does                                                                                                                         |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| `RequestID`        | new `req_...` ID per request: `X-Request-Id` response header, `request_id` log attribute, `RequestIDFrom(ctx)`; client IDs are ignored |
| `AccessLog(log)`   | one `request` line when the request ends: `method`, `path`, `status`, `bytes`, `took`; 5xx at `ERROR`, the rest at `INFO`   |
| `Recover(log)`     | a panic becomes an `ERROR` with `stack` and a plain 500; `http.ErrAbortHandler` is passed on                                 |
| `SecureHeaders`    | `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `Content-Security-Policy: frame-ancestors 'none'`         |
| `MaxBody(n)`       | bodies over `n` bytes fail to read with `*http.MaxBytesError`; `DefaultMaxBody` is 1 MiB                                    |

CSRF is Go's `http.CrossOriginProtection`: unsafe methods (POST, PUT, ...) from another origin get a 403, using `Sec-Fetch-Site` and `Origin`. No tokens needed.

`AccessLog` wraps the writer with chi's `middleware.WrapResponseWriter`, which keeps `Flush` working, so Datastar SSE streams are unaffected.

## Not included, on purpose

- **Real client IP** (chi `RealIP`): trusts `X-Forwarded-For` blindly, so anyone can spoof it. Add it behind a trusted-proxy setting when deploying behind one.
- **Request timeouts** (chi `Timeout`): would cut long-lived SSE streams. The server has `ReadHeaderTimeout`; handlers use their context.
- **Validation**: handlers decode their input and call [validate](validate.md) themselves.
