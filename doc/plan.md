# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth web layer

Cookie, current-user middleware, login, register and logout are built ([auth.md](auth.md#in-the-app)). Still to do:

- Account page: change password, "my sessions" with revoke one / revoke others (guard it with `sessions.RequireUser`, [auth.md](auth.md#http-pkgauthauthweb)).
- Client IP behind a proxy: a trusted-proxy setting; `Meta.IP` is `RemoteAddr` for now.

Scope stays core: no password reset, email verification or login throttling yet.

## Views and UI kit

Decided 2026-12-21. Two layers: `views/` (app markup) built from `pkg/ui` (a component kit with no app knowledge).

```
views/              package views, one file per area; any cmd/* can import it
  (built: see views.md)
pkg/ui/             component kit (skeleton built: see ui.md)
  button.templ field.templ form.templ combobox.templ dialog.templ ...
cmd/web/            handlers + routes only; no .templ files
```

- **Interactivity: Datastar everywhere, native elements as the base.** `<dialog>`, popover, `<details>` and native validation give semantics and focus; Datastar drives them (`data-on`, `data-attr`, `data-show`). No custom elements for now; revisit if a widget's expressions get unwieldy (combobox is the test case).
- **No-JS**: forms keep `method`/`action` and links are real links; widgets may need JS.
- **Forms are form-encoded**: named inputs, `@post(url, {contentType: 'form'})`, handlers read `r.FormValue`. Signals hold UI state only (open, loading, query).
- **Error slots**: `ui.Field` and `ui.Form` include them.
- **Component API**: one `XProps` struct per component plus `Attrs templ.Attributes` for passthrough; zero values are sensible defaults.
- **Signal namespace**: interactive components take a required `ID`; signals are `$<id>.<name>`, DOM ids `<id>-<part>`.
- **Combobox**: server-filtered. Input `data-bind` to `$<id>.q`, debounced `@get(optionsURL)`; `ui.ComboboxQuery(r, id)` reads the query from Datastar's signals, `ui.ComboboxOptions(id, opts)` renders the listbox to patch. The chosen value posts as a hidden named input.
- **Flash/toasts**: Datastar responses append a toast to `#toasts`; redirects carry the message in a short-lived signed cookie, shown and cleared by the next page.
- **Gallery**: `/dev/ui` renders every component in every state, mounted only when a dev config flag is set.

v1 components: Button, Field, Textarea, Select, Checkbox/Radio, Form; Combobox; Dialog, Popover; Toast, Card, Alert, Table, Tabs, Empty state.

Suggested order: (1) ~~`views/` move + `LayoutData`~~ done ([views.md](views.md)), (2) ~~`pkg/ui` skeleton: assets, ui.css split, vendored Datastar, slots, ds helpers~~ done ([ui.md](ui.md)), (3) form basics + gallery, (4) dialog/popover, (5) combobox, (6) toasts + flash cookie, (7) remaining feedback/layout pieces. Each step gets `doc/ui.md` / `doc/views.md` updates.

## Build order

1. ~~`pkg/clock`, `pkg/secure` (tokens + IDs)~~ done
2. ~~`pkg/dbtx`, `pkg/sqlite`, `pkg/migrate`~~ done
3. ~~Logging, `pkg/run`; `cmd/web` gets graceful shutdown~~ done
4. ~~`pkg/events`~~ done
5. ~~`pkg/jobs` (with cleanup job)~~ done
6. ~~`pkg/mail` (console)~~ done ([mail.md](mail.md))
7. ~~Passwords, in `pkg/secure`~~ done ([secure.md](secure.md))
8. ~~`pkg/auth`: migrations, repository, service; session sweep as a recurring job~~ done ([auth.md](auth.md))
9. Auth web layer: ~~session cookie, current-user middleware, login/register~~ done; account page next

## Later

- Web layer: cookies (middleware, CSRF, request IDs and error rendering are done: [web.md](web.md))
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
