# web

`pkg/web` is HTTP middleware and error-to-HTTP mapping that know nothing about the app. Each one is a plain `func(http.Handler) http.Handler`, so it works with chi's `r.Use` and with `net/http`.

```go
router.Use(
	web.RequestID,        // first, so every log line below carries request_id
	web.AccessLog(log),   // sees the status Recover writes
	web.Recover(log, renderError), // renderError: the app's error renderer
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
| `Recover(log, render)` | a panic becomes an `ERROR` with `stack`, then `render(w, r, web.ErrPanic)` writes the 500 (plain text if `render` is nil); `http.ErrAbortHandler` is passed on |
| `SecureHeaders`    | `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `Content-Security-Policy: frame-ancestors 'none'`         |
| `MaxBody(n)`       | bodies over `n` bytes fail to read with `*http.MaxBytesError`; `DefaultMaxBody` is 1 MiB                                    |

CSRF is Go's `http.CrossOriginProtection`: unsafe methods (POST, PUT, ...) from another origin get a 403, using `Sec-Fetch-Site` and `Origin`. No tokens needed.

`AccessLog` wraps the writer with chi's `middleware.WrapResponseWriter`, which keeps `Flush` working, so Datastar SSE streams are unaffected.

## Errors

The only place error kinds meet HTTP. Everything here works on any error; non-`apperr` errors count as internal.

| Function                | Returns                                                                         |
| ----------------------- | ------------------------------------------------------------------------------- |
| `Status(err)`           | `invalid` 422, `not_found` 404, `conflict` 409, `unauthorized` 401, `forbidden` 403, `unavailable` 503, `rate_limited` 429, else 500 |
| `Message(err)`          | the apperr `Message`, or a generic text for the kind; never an error's details |
| `Fields(err)`           | the field errors, if any                                                        |
| `WriteJSONError(w, err)`| status + `{"kind", "message", "fields"}`; fields stay codes and params          |
| `IsDatastar(r)`         | whether Datastar sent the request (`Datastar-Request: true`)                    |
| `ErrPanic`              | what `Recover` renders; already logged, so renderers skip logging it            |

### In the app

`cmd/web/errors.go` has the renderer; handlers call it for any error:

```go
if err != nil {
	errs.render(w, r, err)
	return
}
```

It logs 5xx at `ERROR` with the details (and the request ID), 4xx at `DEBUG`, then answers in the form the request wants:

| Request                      | Response                                                                       |
| ---------------------------- | ------------------------------------------------------------------------------ |
| Datastar                     | **200** SSE: clear every `.error-slot`, fill `#form-error` and each failing field's slot. Datastar ignores bodies of non-200 responses. |
| `Accept: text/html`          | real status + an HTML error page with the request ID                           |
| anything else                | real status + JSON (`WriteJSONError`)                                          |

Templates mark where errors go:

```templ
<input name="email"/>
@fieldError("email")   // <p id="error-email" class="error-slot"></p>
@formError()           // <p id="form-error" ...>, one per page
```

Field codes become text in `fieldMessage` (`cmd/web/errors.go`), the one place to add wording or, later, translation. Unknown routes go through the renderer as `NotFound`.

## Not included, on purpose

- **Real client IP** (chi `RealIP`): trusts `X-Forwarded-For` blindly, so anyone can spoof it. Add it behind a trusted-proxy setting when deploying behind one.
- **Request timeouts** (chi `Timeout`): would cut long-lived SSE streams. The server has `ReadHeaderTimeout`; handlers use their context.
- **Validation**: handlers decode their input and call [validate](validate.md) themselves.
