# web

`pkg/web` is the HTTP layer that knows nothing about the app: middleware, the error-to-HTTP mapping, a `Renderer` for pages, patches, redirects and errors, and the HTTP `Server`.

```go
rn := web.NewRenderer(web.RendererOptions{ErrorPage: errorPage, Logger: log})
// errorPage: func(r, status, message, requestID) templ.Component

router.Use(
	web.RequestID,        // first, so every log line below carries request_id
	web.AccessLog(log),   // sees the status Recover writes
	web.Recover(log, rn.Error),
	http.NewCrossOriginProtection().Handler, // CSRF, from the standard library
	web.SecureHeaders,
	web.MaxBody(web.DefaultMaxBody),
)
```

Order matters: outer ones wrap inner ones. `RequestID` goes first so the access line and any panic log have the ID; `AccessLog` sits outside `Recover` so it logs the 500 that `Recover` writes.

## Middleware

Each one is a plain `func(http.Handler) http.Handler`, so it works with chi's `r.Use` and with `net/http`.

| Middleware         | Does                                                                                                                         |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| `RequestID`        | new `req_...` ID per request: `X-Request-Id` response header, `request_id` log attribute, `RequestIDFrom(ctx)`; client IDs are ignored |
| `AccessLog(log)`   | one `request` line when the request ends: `method`, `path`, `status`, `bytes`, `took`; 5xx at `ERROR`, the rest at `INFO`   |
| `Recover(log, render)` | a panic becomes an `ERROR` with `stack`, then `render(w, r, web.ErrPanic)` writes the 500 (plain text if `render` is nil); `http.ErrAbortHandler` is passed on |
| `SecureHeaders`    | `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `Content-Security-Policy: frame-ancestors 'none'`         |
| `MaxBody(n)`       | bodies over `n` bytes fail to read with `*http.MaxBytesError`; `DefaultMaxBody` is 1 MiB                                    |

CSRF is Go's `http.CrossOriginProtection`: unsafe methods (POST, PUT, ...) from another origin get a 403, using `Sec-Fetch-Site` and `Origin`. No tokens needed.

`AccessLog` wraps the writer with chi's `middleware.WrapResponseWriter`, which keeps `Flush` working, so Datastar SSE streams are unaffected.

## Renderer

Handlers write every response through the `Renderer`; it logs what fails to write (at `DEBUG` when the client is gone, `ERROR` otherwise), so handlers don't.

| Method                  | Writes                                                                            |
| ----------------------- | --------------------------------------------------------------------------------- |
| `rn.Page(w, r, c)`      | `c` as an HTML page                                                               |
| `rn.Patch(w, r, cs...)` | Datastar element patches; each component replaces the element with its id        |
| `rn.Redirect(w, r, url, toasts...)` | a script patch for Datastar, a 303 otherwise; toasts go to the next page in the flash cookie |
| `rn.Notify(w, r, t, cs...)` | Datastar: patches `cs` and appends toast `t`; plain: back to the referring page of this site with `t` as a flash |
| `rn.Error(w, r, err)`   | any error, as the request wants it (below)                                        |
| `rn.CloseDialog(w, r, id, url, t, cs...)` | after a successful post from a dialog: patches `cs`, toast `t` (none if its `Text` is empty), then closes the dialog; a 303 to `url` with `t` as a flash for plain posts |
| `rn.FormError(w, r, err, page)` | a failed form post: like `Error`, but plain posts get their form again ([Forms](#forms)) |

| Option      | Default        | Meaning                                                              |
| ----------- | -------------- | -------------------------------------------------------------------- |
| `ErrorPage` | -              | required: `func(r, status, message, requestID) templ.Component`; `r` lets the page build its layout data |
| `Toast`     | -              | required: `func(web.Toast) templ.Component`, e.g. `ui.Toast`         |
| `Secret`    | -              | required, at least `secure.SecretMinLen` bytes: signs the flash cookie |
| `FieldText` | `FieldMessage` | text for a field error; pass your own to translate                   |
| `Logger`    | `slog.Default` |                                                                      |

### Errors

```go
if err != nil {
	rn.Error(w, r, err)
	return
}
```

`Error` logs 5xx at `ERROR` with the details (and the request ID), 4xx at `DEBUG`, then answers:

| Request                      | Response                                                                       |
| ---------------------------- | ------------------------------------------------------------------------------ |
| Datastar, from a form        | **200** SSE: empty the `.error-slot`s of the form named in the `X-Form` header, fill its message slot (`#form-error-<id>`) and each failing field's slot. Datastar ignores bodies of non-200 responses. |
| Datastar, anything else      | **200** SSE: an error toast with the message                                  |
| `Accept: text/html`          | real status + `ErrorPage` with the request ID                                  |
| anything else                | real status + JSON (`WriteJSONError`)                                          |

Templates mark where errors go with the slot components of [ui](../ui/README.md#error-slots). `pkg/web` owns only the contract both sides use: `ErrorSlotClass`, `FormHeader`, `FormErrorID(form)`, `FieldErrorID(field)` and `ToastsID`. Slots are filled by their contents (`<span>` with the escaped text) through an `[id="..."]` selector, so ids with dots work and the slot markup lives only in `pkg/ui`.

`FieldMessage(f)` is the English text for every `validate.Code*` and `secure.Code*` code; a new code gets a case there (a test checks each has one).

### Forms

Form handlers answer errors with `FormError` instead, so a post without JS comes back to its form rather than to the error page:

```go
rn.FormError(w, r, err, func(f web.FormState) templ.Component {
	return views.RegisterPage(layoutData(r), f)
})
```

| Request                       | Response                                                         |
| ----------------------------- | ---------------------------------------------------------------- |
| Datastar, or a 5xx error      | same as `Error`                                                  |
| anything else, 4xx            | real status + `page(state)`: the posted values (`r.PostForm`), the message and the first text per field |

`FormState{Values, Message, Errors}` has `Posted()`, `Value(name)` and `Error(name)`; the zero value is a fresh form. [ui](../ui/README.md#forms) controls take it as `Field.State`.

### Mapping

The only place error kinds meet HTTP. Everything here works on any error; non-`apperr` errors count as internal.

| Function                | Returns                                                                         |
| ----------------------- | ------------------------------------------------------------------------------- |
| `Status(err)`           | `invalid` 422, `not_found` 404, `conflict` 409, `unauthorized` 401, `forbidden` 403, `unavailable` 503, `rate_limited` 429, else 500 |
| `Message(err)`          | the apperr `Message`, or a generic text for the kind; never an error's details |
| `Fields(err)`           | the field errors, if any                                                        |
| `WriteJSONError(w, err)`| status + `{"kind", "message", "fields"}`; fields stay codes and params          |
| `IsDatastar(r)`         | whether Datastar sent the request (`Datastar-Request: true`)                    |
| `ErrPanic`              | what `Recover` renders; already logged, so `Error` skips logging it             |

## Toasts and flash

`web.Toast{Kind, Text}` is a short message in the corner of the page. Kinds: `Success`, `Info` (hide by themselves), `Warning`, `Error` (stay until closed). Handlers send them through the renderer (`Notify`, `Redirect`, `CloseDialog` above); the markup is `RendererOptions.Toast`, appended to `#ui-toasts` (`ToastsID`).

A toast given to `Redirect` travels in the `flash` cookie: signed with the app secret (`secure.Signer`, purpose `flash`), HttpOnly, one minute. `rn.LoadFlash` middleware hands it to the next full page load (GET, not Datastar) and clears it; read it with `web.Flashes(ctx)`. A cookie that fails to verify is dropped.

```go
router.Use(sessions.Load, rn.LoadFlash)
rn.Redirect(w, r, "/", web.Toast{Kind: web.Success, Text: "Welcome back."})
```

## Assets

`web.NewAssets(fsys, prefix)` serves static files (usually embedded) under `prefix` with content-hashed URLs. It hashes every file once (it panics if `fsys` can't be read, which embedded files never fail).

| Method          | Does                                                                          |
| --------------- | ----------------------------------------------------------------------------- |
| `a.URL(name)`   | `prefix + name + "?v=<hash>"`; an unknown name gets no hash (its link 404s)  |
| `a.ServeHTTP`   | serves known files only (no directory listings); `Cache-Control: immutable` for a year with the current hash, `no-cache` without or with an old one |

[ui](../ui/README.md#assets) and [views](../views/README.md) each wrap one around their embedded `static/`.

## Server

`web.NewServer(web.ServerOptions{...})` is the HTTP server as a [run](../run/README.md) service. `Start` listens before it returns, so a taken port fails at startup; a `Serve` error after that calls `Fail`, which starts shutdown. `Shutdown` waits for requests in flight and closes connections still open at the deadline. `Addr()` is the bound address (useful with `":0"`).

| Option              | Default | Meaning                                              |
| ------------------- | ------- | ---------------------------------------------------- |
| `Addr`, `Handler`   | -       | `Handler` is required                                |
| `Fail`              | -       | the cancel func of `context.WithCancelCause`; without it serve errors are only logged |
| `ReadHeaderTimeout` | 10s     | against slow-loris clients                           |
| `IdleTimeout`       | 2m      | closes idle keep-alive connections                   |
| `Logger`            | default | also gets net/http's own error log                   |

## Not included, on purpose

- **Real client IP** (chi `RealIP`): trusts `X-Forwarded-For` blindly, so anyone can spoof it. Add it behind a trusted-proxy setting when deploying behind one.
- **Request timeouts** (chi `Timeout`): would cut long-lived SSE streams. The server has `ReadHeaderTimeout`; handlers use their context.
- **Validation**: handlers decode their input and call [validate](../validate/README.md) themselves.
