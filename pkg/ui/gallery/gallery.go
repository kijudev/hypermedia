package gallery

import (
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/a-h/templ"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/ui"
	"hypermedia/pkg/validate"
	"hypermedia/pkg/web"
)

type Options struct {
	Prefix   string
	Renderer *web.Renderer
	Page     func(r *http.Request, title string, body templ.Component) templ.Component
}

type gallery struct {
	opts  Options
	loads *atomic.Int64
}

type states struct {
	form   web.FormState
	dialog web.FormState
}

func New(opts Options) http.Handler {
	if opts.Prefix == "" || opts.Renderer == nil || opts.Page == nil {
		panic("gallery: Options.Prefix, Renderer and Page are required")
	}

	g := gallery{opts: opts, loads: &atomic.Int64{}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+opts.Prefix, g.index)
	mux.HandleFunc("GET "+opts.Prefix+"/{$}", g.index)
	mux.HandleFunc("POST "+opts.Prefix+formPath, g.submit)
	mux.HandleFunc("POST "+opts.Prefix+dialogPath, g.dialogSubmit)
	mux.HandleFunc("GET "+opts.Prefix+dialogBodyPath, g.dialogBody)
	mux.HandleFunc("POST "+opts.Prefix+confirmOKPath, g.confirmOK)
	mux.HandleFunc("POST "+opts.Prefix+confirmBadPath, g.confirmBad)
	mux.HandleFunc("GET "+opts.Prefix+countriesPath, g.countries)
	mux.HandleFunc("POST "+opts.Prefix+toastPath, g.toast)
	mux.HandleFunc("POST "+opts.Prefix+flashPath, g.flash)
	mux.HandleFunc("POST "+opts.Prefix+failPath, g.fail)

	return mux
}

func (g gallery) index(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.Page(w, r, g.page(r, states{}))
}

func (g gallery) page(r *http.Request, st states) templ.Component {
	return g.opts.Page(r, "UI gallery", galleryPage(g.opts.Prefix, st))
}

func (g gallery) submit(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(demoDelay):
	case <-r.Context().Done():
		return
	}

	v := validate.New()
	v.String("name", r.FormValue("name")).Required().MinLen(demoMinName)
	v.String("email", r.FormValue("email")).Required().Email()
	v.String("role", r.FormValue("role")).Required().OneOf(values(roles)...)
	v.String("plan", r.FormValue("plan")).Required().OneOf(values(plans)...)
	v.String("country", r.FormValue("country")).Required().OneOf(values(countries)...)
	v.Check(r.FormValue("agree") == "true", "agree", validate.CodeRequired)

	if err := v.Err("Please fix the highlighted fields."); err != nil {
		g.opts.Renderer.FormError(w, r, err, func(f web.FormState) templ.Component {
			return g.page(r, states{form: f})
		})

		return
	}

	g.opts.Renderer.Redirect(w, r, g.opts.Prefix, web.Toast{Kind: web.Success, Text: "Form sent."})
}

func (g gallery) dialogSubmit(w http.ResponseWriter, r *http.Request) {
	v := validate.New()
	v.String("title", r.FormValue("title")).Required().MinLen(demoMinName)

	if err := v.Err("Please fix the highlighted fields."); err != nil {
		g.opts.Renderer.FormError(w, r, err, func(f web.FormState) templ.Component {
			return g.page(r, states{dialog: f})
		})

		return
	}

	g.opts.Renderer.CloseDialog(w, r, dialogID, g.opts.Prefix, web.Toast{Kind: web.Success, Text: "Project created."})
}

func (g gallery) dialogBody(w http.ResponseWriter, r *http.Request) {
	body := lazyBody(g.loads.Add(1))

	if web.IsDatastar(r) {
		g.opts.Renderer.Patch(w, r, body)

		return
	}

	g.opts.Renderer.Page(w, r, g.opts.Page(r, "Lazy dialog", body))
}

func (g gallery) countries(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(ui.ComboboxQuery(r, countryID))

	found := []ui.Option{}
	for _, c := range countries {
		if len(found) == maxCountries {
			break
		}

		if strings.Contains(strings.ToLower(c.Label), q) {
			found = append(found, c)
		}
	}

	g.opts.Renderer.Patch(w, r, ui.ComboboxOptions(countryID, found))
}

func (g gallery) toast(w http.ResponseWriter, r *http.Request) {
	kind := web.ToastKind(r.FormValue("kind"))
	g.opts.Renderer.Notify(w, r, web.Toast{Kind: kind, Text: toastTexts[kind]})
}

func (g gallery) flash(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.Redirect(w, r, g.opts.Prefix, web.Toast{Kind: web.Success, Text: "This toast came through a redirect."})
}

func (g gallery) fail(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.Error(w, r, apperr.Unavailable("The service is down, try again later."))
}

func (g gallery) confirmOK(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.CloseDialog(w, r, confirmOKID, g.opts.Prefix, web.Toast{Kind: web.Success, Text: "Device signed out."})
}

func (g gallery) confirmBad(w http.ResponseWriter, r *http.Request) {
	g.opts.Renderer.Error(w, r, apperr.Conflict("This was already done."))
}

var (
	roles      = []ui.Option{{Value: "admin", Label: "Admin"}, {Value: "editor", Label: "Editor"}, {Value: "viewer", Label: "Viewer"}}
	plans      = []ui.Option{{Value: "free", Label: "Free"}, {Value: "pro", Label: "Pro"}}
	toastKinds = []web.ToastKind{web.Success, web.Info, web.Warning, web.Error}
	toastTexts = map[web.ToastKind]string{
		web.Success: "Saved. This hides by itself; hover to keep it.",
		web.Info:    "Heads up: info hides by itself too.",
		web.Warning: "Careful: warnings stay until closed.",
		web.Error:   "Something failed: errors stay until closed.",
	}
	countries = []ui.Option{
		{Value: "AR", Label: "Argentina"}, {Value: "AU", Label: "Australia"}, {Value: "AT", Label: "Austria"},
		{Value: "BE", Label: "Belgium"}, {Value: "BR", Label: "Brazil"}, {Value: "CA", Label: "Canada"},
		{Value: "CL", Label: "Chile"}, {Value: "CN", Label: "China"}, {Value: "CZ", Label: "Czechia"},
		{Value: "DK", Label: "Denmark"}, {Value: "EG", Label: "Egypt"}, {Value: "EE", Label: "Estonia"},
		{Value: "FI", Label: "Finland"}, {Value: "FR", Label: "France"}, {Value: "DE", Label: "Germany"},
		{Value: "GR", Label: "Greece"}, {Value: "HU", Label: "Hungary"}, {Value: "IS", Label: "Iceland"},
		{Value: "IN", Label: "India"}, {Value: "IE", Label: "Ireland"}, {Value: "IT", Label: "Italy"},
		{Value: "JP", Label: "Japan"}, {Value: "KE", Label: "Kenya"}, {Value: "LT", Label: "Lithuania"},
		{Value: "MX", Label: "Mexico"}, {Value: "NL", Label: "Netherlands"}, {Value: "NZ", Label: "New Zealand"},
		{Value: "NO", Label: "Norway"}, {Value: "PL", Label: "Poland"}, {Value: "PT", Label: "Portugal"},
		{Value: "ES", Label: "Spain"}, {Value: "SE", Label: "Sweden"}, {Value: "CH", Label: "Switzerland"},
		{Value: "UA", Label: "Ukraine"}, {Value: "GB", Label: "United Kingdom"}, {Value: "US", Label: "United States"},
	}
)

func values(opts []ui.Option) []string {
	vs := make([]string, 0, len(opts))
	for _, o := range opts {
		vs = append(vs, o.Value)
	}

	return vs
}
