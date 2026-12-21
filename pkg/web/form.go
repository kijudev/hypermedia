package web

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"

	"hypermedia/pkg/logging"
)

// FormState is what a form needs to render again after a failed post
// without JS: the posted values and the error messages. The zero value is a
// fresh form.
type FormState struct {
	Values  url.Values        // posted values; nil when the form wasn't posted
	Message string            // form-level message
	Errors  map[string]string // field name -> message
}

// Posted reports whether the state comes from a post (not a fresh form).
func (f FormState) Posted() bool {
	return f.Values != nil
}

// Value is the posted value of the field name.
func (f FormState) Value(name string) string {
	return f.Values.Get(name)
}

// Error is the message of the field name, empty if it has none.
func (f FormState) Error(name string) string {
	return f.Errors[name]
}

// FormError answers a failed form post. Datastar requests get the usual
// slot patches (see Error). A browser posting without JS gets page rendered
// again with the posted values and messages, under the error's status, as
// long as the error is the user's to fix (4xx); anything else goes to Error.
func (rn *Renderer) FormError(w http.ResponseWriter, r *http.Request, err error, page func(FormState) templ.Component) {
	status := Status(err)
	if IsDatastar(r) || status >= http.StatusInternalServerError {
		rn.Error(w, r, err)

		return
	}

	rn.log.DebugContext(r.Context(), "form rejected", "status", status, logging.Err(err))

	state := FormState{Values: url.Values{}, Message: Message(err), Errors: map[string]string{}}
	if r.PostForm != nil {
		state.Values = r.PostForm
	}

	for _, f := range Fields(err) {
		if _, ok := state.Errors[f.Field]; !ok {
			state.Errors[f.Field] = rn.opts.FieldText(f)
		}
	}

	w.Header().Set("Content-Type", htmlContentType)
	w.WriteHeader(status)

	rn.written(r, "render form", page(state).Render(r.Context(), w))
}
