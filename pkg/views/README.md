# views

`pkg/views` (`package views`) holds the app's markup: the page shell, pages, partials and the error page, plus the app's stylesheet. It is the one app-specific package under `pkg/`: built from the [ui](../ui/README.md) kit, imported by any binary under `cmd/`; handlers stay in `cmd/`.

```
pkg/views/
  layout.templ      LayoutData + the page shell (unexported layout)
  errors.templ      ErrorPage, given to web.Renderer
  index.templ       Index, Hello
  auth.templ        LoginPage, RegisterPage
  assets.go         Asset, Static: the app's embedded files
  static/
    app.css         the app's styles, layer app, on top of the kit's
```

`Asset("app.css")` is the hashed URL of an app file; routes mount `Static()` at `StaticPrefix` (`/static/app/`, next to the kit's `/static/ui/`). Components come from [ui](../ui/README.md). The shell's `<head>` is `@ui.Head()` (the kit's stylesheets and Datastar), then `app.css`.

One file per area; a page and the partials it patches live together.

## Styles

Two stylesheets with one job each: the kit's (`pkg/ui/static/css/`) styles components, `app.css` styles the app's own markup (header, main, page-specific bits) and restyles the kit. `app.css` is in layer `app`, so it wins without specificity fights. Use the kit's tokens for every value (`var(--space-4)`, `var(--color-muted)`), and restyle the kit by overriding tokens on `:root`, not by targeting its classes:

```css
@layer app {
	:root {
		--color-accent: oklch(55% 0.2 150);
		--radius: 0.25rem;
	}
}
```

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
| `layoutData(r)`         | builds `LayoutData` from the request (current user via `auth`)     |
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
- `views` may import `pkg/...`, never `cmd/...`; no other `pkg/` package imports `views` (the kit never knows the app).
- Partials that a patch replaces keep a stable `id` on their root element.
