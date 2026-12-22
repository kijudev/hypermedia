# ui

`pkg/ui` is the component kit: templ components, their stylesheet and the Datastar client, all embedded. It knows nothing about the app; [views](../views/README.md) builds pages from it. It may import `pkg/web` (for the error slot contract), never the reverse.

```
pkg/ui/
  ui.go          Asset, Static: the embedded files; stylesheets, their load order
  head.templ     Head: the kit's <link>s and Datastar
  ds.go          Datastar expression helpers
  field.go       Field, Option: what form controls share
  field.templ    Input, Textarea, Select, Checkbox, RadioGroup
  button.templ   Button
  form.templ     Form
  dialog.templ   Dialog, DialogBody, Confirm
  popover.templ  Popover, Menu
  combobox.*     Combobox, ComboboxOptions, ComboboxQuery
  toast.templ    Toasts, Toast
  invoke.go      Opens, Closes, Toggles: button attributes for them
  slots.templ    FieldError, FormError
  gallery/       the showcase, mounted at /dev/ui in dev mode
  static/
    css/
      tokens.css   every design value as a variable; declares the layers
      reset.css    a small modern reset
      base.css     plain elements: body, links, headings, inputs
      layout.css   .stack, .cluster, .card
      button.css, form.css, dialog.css, popover.css, combobox.css, toast.css
    datastar.js  vendored, pinned (just datastar)
```

## Assets

```templ
<head>
	@ui.Head()
	<link rel="stylesheet" href={ Asset("app.css") }/>
</head>
```

```go
router.Handle(ui.StaticPrefix+"*", ui.Static()) // /static/ui/
```

`Head()` links the kit's stylesheets in load order (the `stylesheets` list in `ui.go`) and Datastar. `Asset(name)` is a hashed URL (`/static/ui/css/button.css?v=e74f6cd70e54`) from [web.Assets](../web/README.md#assets); files are hashed once on first use. Requests with the current hash are cached for a year, so a deploy busts caches by itself.

Datastar is vendored, not loaded from a CDN: bump `datastar_version` in the justfile, run `just datastar`, commit `static/datastar.js`.

## CSS

One file per concern under `static/css/`, each in a cascade layer. `tokens.css` loads first and declares the order, so later layers win and specificity never fights:

```css
@layer ui.tokens, ui.reset, ui.base, ui.components, app;
```

The app's stylesheet ([views](../views/README.md#styles)) is all in layer `app`, so app rules win over the kit.

**Tokens.** Every color, space, radius, border, shadow, size, duration and z-index lives in `tokens.css`; the other files use only `var(--...)`. Two tiers:

| Group     | Tokens                                                                                   |
| --------- | ---------------------------------------------------------------------------------------- |
| Colors    | `--color-bg`, `-surface`, `-fg`, `-muted`, `-border`, `-accent`, `-accent-fg`, `-danger`, `-danger-fg`, `-success`, `-warning` |
| States    | `--color-accent-hover`, `-danger-hover`, `-surface-hover`, `-hover`, `-selected`, `--opacity-disabled` (derived from the colors) |
| Overlays  | `--backdrop`, `--shadow-sm`, `--shadow-lg`                                               |
| Space     | `--space` (base), `--space-1` ... `--space-6` (0.25, 0.5, 0.75, 1, 1.5, 3 x base)       |
| Radius    | `--radius` (base), `--radius-sm`, `-md`, `-lg`, `--radius-round`                        |
| Borders   | `--border-width`, `-md`, `-lg`, `--border` (the default border), `--focus-ring`, `--focus-offset` |
| Type      | `--font-sans`, `--text` (base), `--text-sm`, `-md`, `-lg`, `-xl`, `--leading`, `--leading-tight`, `--weight-medium`, `--weight-bold`, `--underline-offset` |
| Sizes     | `--size-content`, `--size-toast`, `--size-menu`, `--size-listbox`, `--size-check`       |
| Motion    | `--duration-fast`, `-normal`, `-spin`, `--toast-delay`                                   |
| Stacking  | `--z-dropdown`, `--z-toast`                                                              |

Scales derive from their base, so one override shifts a whole scale (`--space: 0.875rem` makes everything denser); colors use `light-dark()` and follow the OS theme, and the state colors follow the base colors. Restyle the kit by overriding tokens on `:root` in the app layer, not by targeting its classes.

A new component gets its own file (in layer `ui.components`, using only tokens) and an entry in `stylesheets`.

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

## Forms

```templ
@ui.Form(ui.FormProps{ID: "register", Action: "/register", State: f}) {
	@ui.Input(ui.InputProps{Name: "email", Label: "Email", Required: true, State: f, Type: "email", Autocomplete: "email"})
	@ui.Button(ui.ButtonProps{Type: "submit"}) { Create account }
}
```

**Form** posts form-encoded both ways: `method`/`action` without JS, `@post` through Datastar with it. It holds its own message slot (`#form-error-<id>`): its requests name it in the `X-Form` header, so a page can hold many forms. While its request is in flight `$<id>._busy` is true (the `_` keeps it out of requests): the form is `aria-busy`, its submit buttons spin, and further submits are ignored. `ID` is required and must be a JS identifier.

**Controls** each render label, control, hint and error slot, wired with `aria-describedby`. They embed `ui.Field`, whose fields go straight into the props literal (`ui.InputProps{Name: "email", Type: "email"}`):

| Field      | Meaning                                                                     |
| ---------- | --------------------------------------------------------------------------- |
| `Name`     | input name and id; dot paths are fine                                       |
| `Label`, `Hint` | label text; help text under the control                                |
| `Value`    | initial value (e.g. from the database)                                      |
| `Required`, `Disabled` | the HTML attributes                                             |
| `State`    | `web.FormState` after a failed post without JS: its posted value wins over `Value`, its message fills the slot and sets `aria-invalid` |

| Component    | Own props                                                    |
| ------------ | ------------------------------------------------------------ |
| `Input`      | `Type` (`text` by default), `Autocomplete`, `Placeholder`; a password never shows a posted value |
| `Textarea`   | `Rows`, `Placeholder`                                        |
| `Select`     | `Options []ui.Option`, `Placeholder` (an empty first choice) |
| `Checkbox`   | `Checked` (initial); posts `"true"` when ticked             |
| `RadioGroup` | `Options`; a `<fieldset>` with `Label` as legend            |

Every props struct has `Attrs templ.Attributes` for extra attributes (`data-*`, ...).

The handler side: on error, `formError(rn, w, r, err, views.RegisterPage)` in `cmd/web` (wrapping [web.Renderer.FormError](../web/README.md#forms)) patches the slots for Datastar and renders the page again with the posted values for plain posts.

## Buttons

`Button(ButtonProps{Variant, Type, Href, Disabled, Attrs})`: a `<button>` (`type="button"` unless set), or an `<a>` styled as one when `Href` is set. Variants: `Primary` (default), `Secondary`, `Danger`, `Ghost`, `Link`.

## Dialogs

```templ
@ui.Button(ui.ButtonProps{Attrs: ui.Opens("newProject")}) { New project }

@ui.Dialog(ui.DialogProps{ID: "newProject", Title: "New project", Open: f.Posted()}) {
	@ui.Form(ui.FormProps{ID: "newProjectForm", Action: "/projects", State: f}) { ... }
}
```

A native modal `<dialog>` with a title and a close button. Buttons open and close it with HTML's invokers, `ui.Opens(id)` and `ui.Closes(id)` (`commandfor`/`command`): no JS, Escape closes, focus returns to the button.

| Prop           | Meaning                                                                 |
| -------------- | ----------------------------------------------------------------------- |
| `ID`           | required, a JS identifier; parts are `<id>-title`, `<id>-body`          |
| `ContentURL`   | lazy: GETs it each time the dialog opens; the handler patches `ui.DialogBody(id)` |
| `Fallback`     | a lazy dialog's link without JS: a page with the same content           |
| `LightDismiss` | close on a click outside (`closedby="any"`); off by default so forms keep their input |
| `Open`         | render it open (non-modal): after a failed post from it without JS     |

A form inside closes the dialog on success with [web.Renderer.CloseDialog](../web/README.md#renderer) (patches, then `close()`; a redirect without JS). Errors fill the slots inside and the dialog stays open.

## Confirm

```templ
@ui.Confirm(ui.ConfirmProps{ID: "revoke1", Action: "/sessions/1/revoke", Label: "Revoke", Message: "Sign this device out?"})
```

A button opening a small dialog with the message; only its Danger button posts `Action` (Cancel closes). `Title` and `Confirm` (the button text) default to `Label`; `Trigger` is the opening button's variant. Works without JS. Errors show in the dialog (its form is `<id>Form`); on success answer with `rn.CloseDialog(w, r, id, url)`.

## Popovers and menus

```templ
@ui.Button(ui.ButtonProps{Variant: ui.Secondary, Attrs: ui.Toggles("rowMenu")}) { Actions }
@ui.Menu(ui.PopoverProps{ID: "rowMenu"}) {
	<a href="/projects/1">Open</a>
	<form method="post" action="/projects/1/archive"><button type="submit">Archive</button></form>
}
```

`Popover` is a native popover panel; `Menu` is one listing links and buttons, one per row, reached with Tab (no `role=menu`: a plain list is right for site actions and navigation). `ui.Toggles(id)` makes a button toggle it (`popovertarget`); clicking outside or Escape closes it. CSS anchor positioning places it under its button and flips it near the screen edge; browsers without it show it centered.

## Combobox

A text field that searches options on the server; the user must pick one. Single value, needs JS (use a `Select` where it must work without).

```templ
@ui.Combobox(ui.ComboboxProps{
	Name:       "country",
	Label:      "Country",
	Value:      u.Country,
	State:      f,
	ID:         "country",
	OptionsURL: "/countries",
	Text:       countryName(u.Country), // label of the initial Value
})
```

```go
func (h x) countries(w http.ResponseWriter, r *http.Request) {
	q := ui.ComboboxQuery(r, "country")
	h.rn.Patch(w, r, ui.ComboboxOptions("country", h.svc.SearchCountries(r.Context(), q)))
}
```

- The picked option's `Value` posts under `Name` from a hidden input; the visible input shows its `Label`. Typing after a pick clears the value, and leaving the field without picking clears the text, so what shows always matches what posts (`""` when nothing was picked: validate it with `Required`).
- Options load on focus and as you type (debounced), sending only `$<id>.q`. The handler gets the text with `ComboboxQuery(r, id)` and patches `ComboboxOptions(id, opts)`; an empty result shows "No matches".
- Keys: ArrowDown/ArrowUp move the highlight (`aria-activedescendant`), Enter picks, Escape closes; a click picks too.
- Signals: `$<id>.q` (sent), `$<id>._value`, `._open`, `._active` (browser only). Parts: `<id>-input`, `<id>-list`, `<id>-opt-<i>`.

## Toasts

`ui.Toasts(l.Toasts)` is the container, once per page in the layout, holding the flashes a redirect left. `ui.Toast(t)` is one toast; it is `web.RendererOptions.Toast`, so handlers never render it themselves (see [web](../web/README.md#toasts-and-flash)).

Success and info fade out after 5s (a CSS animation; Datastar removes the toast when it ends) and hovering pauses them; warnings and errors stay. Every toast has a close button (needs JS). Errors and warnings are `role="alert"`, the rest `role="status"`. Kind colors: `--color-success`, `--color-warning`, `--color-danger`, `--color-accent` (info); the delay is `--toast-delay`.

## Layout primitives

CSS classes, no components: `.stack` (vertical, `--size-content` wide), `.cluster` (wrapping row), `.card`.

## Gallery

`pkg/ui/gallery` shows every component in its states, plus a demo form that posts with a delay and validates on the server, to try busy states and errors with and without JS. `cmd/web` mounts it at `/dev/ui` when `APP_MODE=dev`; it renders inside the app's shell (`gallery.Options.Page`), so it shows the app's token overrides. A new component gets a section there.

## Error slots

Where [web.Renderer](../web/README.md#errors) puts form error messages (errors outside a form become toasts). The controls and `Form` include theirs; use `FieldError` directly for custom markup. Slots stay in the DOM; an error response fills them by their contents and clears them on the next one. A field whose slot has a message gets the error border by CSS (`:has`), since Datastar patches don't touch the input.

```templ
<input name="email" aria-describedby={ web.FieldErrorID("email") }/>
@ui.FieldError("email")   // <p id="error-email" class="error-slot" aria-live="polite"></p>
```

## Conventions for components

- One `XProps` struct per component plus `Attrs templ.Attributes` for passthrough; zero values are sensible defaults.
- Interactive components take a required `ID`, a valid JS identifier (`country`, `newUser`): their signals are `$<id>.<name>` (`ui.Sig`), their DOM ids `<id>-<part>`.
- Native elements first (`<dialog>`, popover, `<details>`); Datastar drives them.
- Signals the server doesn't need start with `_` (Datastar never sends them).
- Datastar expressions too long for an attribute are built in Go from named parts (see `combobox.go`).
- `aria-*` booleans through `data-attr` go through `ariaBool`: Datastar writes `true` as an empty attribute and drops `false`, which ARIA doesn't understand.
