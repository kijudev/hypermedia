package web

import (
	"errors"
	"html"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/secure"
)

type RendererOptions struct {
	// ErrorPage renders the HTML error page for browsers; required. It gets
	// the request so the page can show what the layout needs (e.g. the user).
	ErrorPage func(r *http.Request, status int, message, requestID string) templ.Component

	// Toast renders one toast, appended to the page's #toasts; required.
	// pkg/ui's Toast fits.
	Toast func(Toast) templ.Component

	// Secret signs flash cookies (toasts carried across a redirect); at
	// least secure.SecretMinLen bytes, required.
	Secret []byte

	// FieldText is the text for a field error; defaults to FieldMessage.
	FieldText func(apperr.FieldError) string

	Logger *slog.Logger // defaults to slog.Default()
}

func (o RendererOptions) withDefaults() RendererOptions {
	if o.FieldText == nil {
		o.FieldText = FieldMessage
	}

	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	return o
}

// Renderer writes responses: pages, Datastar patches, redirects and errors.
// Handlers pass it any error; it logs what fails to write, so they don't.
type Renderer struct {
	opts  RendererOptions
	log   *slog.Logger
	flash *secure.Signer
}

// NewRenderer builds a Renderer; it panics without the required options or
// with a short Secret (config should have caught both).
func NewRenderer(opts RendererOptions) *Renderer {
	if opts.ErrorPage == nil || opts.Toast == nil {
		panic("web: RendererOptions.ErrorPage and Toast are required")
	}

	flash, err := secure.NewSigner(opts.Secret, flashPurpose)
	if err != nil {
		panic("web: RendererOptions.Secret: " + err.Error())
	}

	opts = opts.withDefaults()

	return &Renderer{opts: opts, log: opts.Logger, flash: flash}
}

// FieldErrorID is the id of field's error slot, e.g. "error-items.0.name".
func FieldErrorID(field string) string {
	return fieldErrorPrefix + field
}

// FormErrorID is the id of the message slot of the form with id form:
// "form-error-login".
func FormErrorID(form string) string {
	return formErrorPrefix + form
}

// Page writes c as an HTML page.
func (rn *Renderer) Page(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", htmlContentType)

	rn.written(r, "render page", c.Render(r.Context(), w))
}

// Patch sends components to Datastar; each replaces the element with its id.
func (rn *Renderer) Patch(w http.ResponseWriter, r *http.Request, cs ...templ.Component) {
	sse := datastar.NewSSE(w, r)

	errs := make([]error, 0, len(cs))
	for _, c := range cs {
		errs = append(errs, sse.PatchElementTempl(c))
	}

	rn.written(r, "patch", errors.Join(errs...))
}

// Redirect sends the client to url: a script patch for Datastar, a 303 for
// plain requests. Toasts go along in a flash cookie and show on the next
// page (LoadFlash).
func (rn *Renderer) Redirect(w http.ResponseWriter, r *http.Request, url string, toasts ...Toast) {
	rn.setFlash(w, toasts)

	if IsDatastar(r) {
		rn.written(r, "redirect", datastar.NewSSE(w, r).Redirect(url))

		return
	}

	http.Redirect(w, r, url, http.StatusSeeOther)
}

// Notify shows t along with the patches cs (e.g. the changed row). A plain
// request (no JS) can't be patched: it is redirected back to the page it
// came from, with t as a flash.
func (rn *Renderer) Notify(w http.ResponseWriter, r *http.Request, t Toast, cs ...templ.Component) {
	if !IsDatastar(r) {
		rn.Redirect(w, r, back(r), t)

		return
	}

	sse := datastar.NewSSE(w, r)

	errs := rn.patchAll(sse, cs)
	errs = append(errs, rn.appendToast(sse, t))

	rn.written(r, "notify", errors.Join(errs...))
}

// CloseDialog answers a successful post made from inside a dialog: for
// Datastar it sends the patches cs (e.g. the updated row) and the toast t
// (none when its Text is empty), then closes the dialog with id. A plain
// post had no dialog open (no JS), so it is redirected to url, t as a flash.
func (rn *Renderer) CloseDialog(w http.ResponseWriter, r *http.Request, id, url string, t Toast, cs ...templ.Component) {
	if !IsDatastar(r) {
		rn.Redirect(w, r, url, t)

		return
	}

	sse := datastar.NewSSE(w, r)

	errs := rn.patchAll(sse, cs)
	errs = append(errs, rn.appendToast(sse, t))
	errs = append(errs, sse.ExecuteScript("document.getElementById("+strconv.Quote(id)+")?.close()"))

	rn.written(r, "close dialog", errors.Join(errs...))
}

func (rn *Renderer) patchAll(sse *datastar.ServerSentEventGenerator, cs []templ.Component) []error {
	errs := make([]error, 0, len(cs)+1)
	for _, c := range cs {
		errs = append(errs, sse.PatchElementTempl(c))
	}

	return errs
}

// appendToast adds t to the page's #toasts; a toast without text is none.
func (rn *Renderer) appendToast(sse *datastar.ServerSentEventGenerator, t Toast) error {
	if t.Text == "" {
		return nil
	}

	return sse.PatchElementTempl(rn.opts.Toast(t),
		datastar.WithSelector(idSelector(ToastsID)),
		datastar.WithMode(datastar.ElementPatchModeAppend),
	)
}

// Error writes err the way the request wants it: patches for Datastar, an
// HTML page for browsers, JSON otherwise. Server errors are logged with
// their details at ERROR, the rest at DEBUG; users only ever see Message.
func (rn *Renderer) Error(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()

	switch status := Status(err); {
	case errors.Is(err, ErrPanic):
		// already logged by Recover, with its stack
	case status >= http.StatusInternalServerError:
		rn.log.ErrorContext(ctx, "request failed", "status", status, logging.Err(err))
	default:
		rn.log.DebugContext(ctx, "request rejected", "status", status, logging.Err(err))
	}

	switch {
	case IsDatastar(r):
		rn.patchError(w, r, err)
	case strings.Contains(r.Header.Get("Accept"), "text/html"):
		status := Status(err)

		w.Header().Set("Content-Type", htmlContentType)
		w.WriteHeader(status)

		rn.written(r, "render error page", rn.opts.ErrorPage(r, status, Message(err), RequestIDFrom(ctx)).Render(ctx, w))
	default:
		WriteJSONError(w, err)
	}
}

// patchError shows err on the page. From a form (FormHeader names it): the
// form's error slots are emptied, then its message slot and the slots of
// failing fields filled. From anything else (a button, a lazy load): an
// error toast. The status is 200: Datastar ignores the body of any other.
// Slots are filled by their contents, so their markup stays with the
// templates.
func (rn *Renderer) patchError(w http.ResponseWriter, r *http.Request, err error) {
	sse := datastar.NewSSE(w, r)

	form := r.Header.Get(FormHeader)
	if form == "" {
		rn.written(r, "patch error", rn.appendToast(sse, Toast{Kind: Error, Text: Message(err)}))

		return
	}

	// Emptying the slots (not removing their children) always has targets:
	// Datastar warns about patches that match nothing.
	errs := []error{
		sse.PatchElements("", datastar.WithSelector(idSelector(form)+" ."+ErrorSlotClass), datastar.WithMode(datastar.ElementPatchModeInner)),
		fillSlot(sse, FormErrorID(form), Message(err)),
	}

	for _, f := range Fields(err) {
		errs = append(errs, fillSlot(sse, FieldErrorID(f.Field), rn.opts.FieldText(f)))
	}

	rn.written(r, "patch error", errors.Join(errs...))
}

// fillSlot sets the contents of the error slot with id to text. The selector
// matches the id attribute, since field ids contain dots ("error-items.0.name").
func fillSlot(sse *datastar.ServerSentEventGenerator, id, text string) error {
	return sse.PatchElements(
		"<span>"+html.EscapeString(text)+"</span>",
		datastar.WithSelector(idSelector(id)),
		datastar.WithMode(datastar.ElementPatchModeInner),
	)
}

// idSelector matches the element with id; unlike #id it survives dots and
// anything else in the id.
func idSelector(id string) string {
	return `[id="` + cssStringEscaper.Replace(id) + `"]`
}

// cssStringEscaper escapes text for a double-quoted CSS string.
var cssStringEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// written logs a failed write: at DEBUG when the client is gone (nothing to
// fix), at ERROR otherwise (a broken template).
func (rn *Renderer) written(r *http.Request, what string, err error) {
	if err == nil {
		return
	}

	ctx := r.Context()
	if ctx.Err() != nil {
		rn.log.DebugContext(ctx, what+": client gone", logging.Err(err))

		return
	}

	rn.log.ErrorContext(ctx, what, logging.Err(err))
}
