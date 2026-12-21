# ui

`pkg/ui` is the component kit: templ components, their stylesheet and the Datastar client, all embedded. It knows nothing about the app; [views](views.md) builds pages from it. It may import `pkg/web` (for the error slot contract), never the reverse.

```
pkg/ui/
  ui.go          Asset, Static: the embedded files
  ds.go          Datastar expression helpers
  slots.templ    FieldError, FormError
  static/
    ui.css       reset, tokens, base element styles, components
    datastar.js  vendored, pinned (just datastar)
```

## Assets

```templ
<link rel="stylesheet" href={ ui.Asset("ui.css") }/>
<script type="module" src={ ui.Asset("datastar.js") }></script>
```

```go
router.Handle(ui.StaticPrefix+"*", ui.Static()) // /static/ui/
```

`Asset(name)` is a hashed URL (`/static/ui/ui.css?v=e74f6cd70e54`) from [web.Assets](web.md#assets); files are hashed once on first use. Requests with the current hash are cached for a year, so a deploy busts caches by itself.

Datastar is vendored, not loaded from a CDN: bump `datastar_version` in the justfile, run `just datastar`, commit `static/datastar.js`.

## CSS

`ui.css` declares the layer order, so it loads first:

```css
@layer ui.reset, ui.base, ui.components, app;
```

The app's stylesheet (`views/static/style.css`) puts everything in layer `app`, so app rules win over the kit without specificity fights. Restyle the kit by overriding its tokens on `:root` in the app layer: `--bg`, `--surface`, `--fg`, `--muted`, `--border`, `--accent`, `--danger`, `--radius`, `--space`, `--content`. Colors use `light-dark()` and follow the OS theme.

## Datastar helpers

For the expressions every component repeats; one-offs can stay raw strings.

| Helper              | Gives                                     |
| ------------------- | ----------------------------------------- |
| `PostForm(url)`     | `@post('/x', {contentType: 'form'})`: posts the enclosing form form-encoded, the handler reads `r.FormValue` |
| `Get(url)`          | `@get('/x')`                              |
| `Sig(id, name)`     | `$id.name`, a component's signal path     |

```templ
<form method="post" action="/login" data-on:submit={ ui.PostForm("/login") }>
```

Forms keep `method` and `action`, so they still work without JS.

## Error slots

Where [web.Renderer](web.md#errors) puts error messages. Slots render empty and stay in the DOM; an error response fills them by their contents and clears them on the next one.

```templ
<input name="email" aria-describedby={ web.FieldErrorID("email") }/>
@ui.FieldError("email")   // <p id="error-email" class="error-slot" aria-live="polite"></p>
@ui.FormError()           // <p id="form-error" ...>, one per page
```

## Conventions for components

- One `XProps` struct per component plus `Attrs templ.Attributes` for passthrough; zero values are sensible defaults.
- Interactive components take a required `ID`, a valid JS identifier (`country`, `newUser`): their signals are `$<id>.<name>` (`ui.Sig`), their DOM ids `<id>-<part>`.
- Native elements first (`<dialog>`, popover, `<details>`); Datastar drives them.
