# Plan

What is decided but not built yet. When a part is built, move its details to its own page in `doc/` and delete them here.

## Auth web layer

Cookie, current-user middleware, login, register and logout are built ([auth](../pkg/auth/README.md#in-the-app)). Still to do:

- Account page: change password, "my sessions" with revoke one / revoke others (guard it with `sessions.RequireUser`, [auth](../pkg/auth/README.md#http-web)).
- Client IP behind a proxy: a trusted-proxy setting; `Meta.IP` is `RemoteAddr` for now.

Users and roles are built ([auth](../pkg/auth/README.md#users-and-roles)). Next for them: a registration on/off setting (staff-only sites), an admin users page with a `UserForm`, paging for `Users`.

Scope stays core: no password reset, email verification or login throttling yet.

## Views and UI kit

Decided 2026-12-21. Two layers: `views/` (app markup; moved to `pkg/views` on 2026-12-22, CSS split into per-component files with tokens) built from `pkg/ui` (a component kit with no app knowledge).

```
pkg/views/          package views, one file per area; any cmd/* can import it
  (built: see views.md)
pkg/ui/             component kit (skeleton built: see ui.md)
  button.templ field.templ form.templ combobox.templ dialog.templ ...
cmd/web/            handlers + routes only; no .templ files
```

- **Interactivity: Datastar everywhere, native elements as the base.** `<dialog>`, popover, `<details>` and native validation give semantics and focus; Datastar drives them (`data-on`, `data-attr`, `data-show`). No custom elements for now. The combobox (the stress test) works with inline expressions built in Go; revisit for MultiCombobox or anything harder.
- **No-JS**: forms keep `method`/`action` and links are real links; widgets may need JS.
- **Forms are form-encoded**: named inputs, `@post(url, {contentType: 'form'})`, handlers read `r.FormValue`. Signals hold UI state only (open, loading, query).
- **Component API**: one `XProps` struct per component plus `Attrs templ.Attributes` for passthrough; zero values are sensible defaults.
- **Signal namespace**: interactive components take a required `ID`; signals are `$<id>.<name>`, DOM ids `<id>-<part>`.

v1 components still to build: Card, Alert, Table, Tabs, Empty state.

Suggested order: (1) ~~`views/` move + `LayoutData`~~ done ([views](../pkg/views/README.md)), (2) ~~`pkg/ui` skeleton: assets, ui.css split, vendored Datastar, slots, ds helpers~~ done ([ui](../pkg/ui/README.md)), (3) ~~form basics + gallery~~ done ([ui](../pkg/ui/README.md#forms)), (4) ~~dialog/popover~~ done ([ui](../pkg/ui/README.md#dialogs)), (5) ~~combobox~~ done ([ui](../pkg/ui/README.md#combobox)), (6) ~~toasts + flash cookie~~ done ([ui](../pkg/ui/README.md#toasts), [web](../pkg/web/README.md#toasts-and-flash)), (7) remaining feedback/layout pieces. Each step gets `pkg/ui/README.md` / `pkg/views/README.md` updates.

## Build order

1. ~~`pkg/clock`, `pkg/secure` (tokens + IDs)~~ done
2. ~~`pkg/dbtx`, `pkg/sqlite`, `pkg/migrate`~~ done
3. ~~Logging, `pkg/run`; `cmd/web` gets graceful shutdown~~ done
4. ~~`pkg/events`~~ done
5. ~~`pkg/jobs` (with cleanup job)~~ done
6. ~~`pkg/mail` (console)~~ done ([mail](../pkg/mail/README.md))
7. ~~Passwords, in `pkg/secure`~~ done ([secure](../pkg/secure/README.md))
8. ~~`pkg/auth`: migrations, repository, service; session sweep as a recurring job~~ done ([auth](../pkg/auth/README.md))
9. Auth web layer: ~~session cookie, current-user middleware, login/register~~ done; account page next

## Later

- Web layer: cookies (middleware, CSRF, request IDs and error rendering are done: [web](../pkg/web/README.md))
- Live updates: events -> Datastar SSE
- Login throttling (rate limiter), password reset, email verification
- Health endpoint, SQLite backups (`VACUUM INTO` as a recurring job)
