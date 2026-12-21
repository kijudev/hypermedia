# views

`views/` (`package views`, at the repo root) holds the app's markup: the page shell, pages, partials and the error page. Any binary under `cmd/` can import it; handlers stay in `cmd/`.

```
views/
  layout.templ      LayoutData + the page shell (unexported layout)
  errors.templ      ErrorPage, given to web.Renderer
  index.templ       Index, Hello
  auth.templ        LoginPage, RegisterPage
  assets.go         Asset, Static: the app's embedded files
  static/
    style.css       app styles, in layer app on top of ui.css
```

`Asset("style.css")` is the hashed URL of an app file; routes mount `Static()` at `StaticPrefix` (`/static/`). Components come from [ui](ui.md).

One file per area; a page and the partials it patches live together.

## Data goes in explicitly

Views never read the request context: handlers pass everything in. Every page takes `LayoutData` first, for what the shell shows on every page; page-specific data follows as more parameters or a struct. A page with a form takes `web.FormState` next and passes it to its `ui.Form` and controls, so it can render again after a failed post without JS.

```go
type LayoutData struct {
	User   *auth.User  // nil for guests
	Toasts []web.Toast // flashes from a redirect (web.Flashes)
}
```

The page sets its own title (`@layout(l, "Log in") { ... }`). In `cmd/web/views.go`:

| Helper                  | Does                                                               |
| ----------------------- | ------------------------------------------------------------------ |
| `layoutData(r)`         | builds `LayoutData` from the request (current user via `authweb`)  |
| `page(rn, views.X)`     | a handler for a page that needs only `LayoutData`                  |
| `errorPage`             | `web.RendererOptions.ErrorPage`, so error pages show the user too  |
| `formPage(rn, views.X)` | a handler for a form page, fresh (`views.X(l, web.FormState{})`)    |
| `formError(rn, w, r, err, views.X)` | a failed post of that form (`web.Renderer.FormError`)  |
| `shell`                 | `gallery.Options.Page`: a body inside `views.Shell`                 |

```go
router.Get("/", page(rn, views.Index))

router.Get("/login", formPage(rn, views.LoginPage))
formError(rn, w, r, err, views.LoginPage) // in the POST handler

rn.Page(w, r, views.Account(layoutData(r), sessions))
rn.Patch(w, r, views.Hello(version))
```

## Rules

- `Shell(l, title, body)` is the page shell around a body built elsewhere (the ui gallery).
- Exported: pages and partials handlers render. Unexported: the shell and pieces used only inside `views`.
- `views` may import `pkg/...`, never `cmd/...`.
- Partials that a patch replaces keep a stable `id` on their root element.
