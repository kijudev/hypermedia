package unit

import (
	"context"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"hypermedia/pkg/ui"
	"hypermedia/pkg/web"
)

func TestDatastarHelpers(t *testing.T) {
	for got, want := range map[string]string{
		ui.PostForm("/login"):  "@post('/login', {contentType: 'form'})",
		ui.PostForm("/it's"):   `@post('/it\'s', {contentType: 'form'})`,
		ui.Get("/hello?a=1"):   "@get('/hello?a=1')",
		ui.Sig("country", "q"): "$country.q",
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestErrorSlotsMatchTheRenderer(t *testing.T) {
	var b strings.Builder
	if err := ui.FieldError("items.0.name").Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	for _, want := range []string{
		`id="` + web.FieldErrorID("items.0.name") + `"`,
		`class="` + web.ErrorSlotClass + `"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("slots lack %s:\n%s", want, html)
		}
	}
}

func TestHeadLinksServedKitFiles(t *testing.T) {
	head := render(t, ui.Head())

	// tokens.css declares the cascade layers, so it must load first.
	urls := regexp.MustCompile(`(?:href|src)="([^"]+)"`).FindAllStringSubmatch(head, -1)
	if len(urls) == 0 || !strings.Contains(urls[0][1], "tokens.css") {
		t.Fatalf("head doesn't start with tokens.css:\n%s", head)
	}

	for _, u := range urls {
		target := html.UnescapeString(u[1])
		rec := httptest.NewRecorder()
		ui.Static().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Errorf("%s: status %d, %d bytes", target, rec.Code, rec.Body.Len())
		}
	}
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func TestFieldsShowPostedStateButNeverPasswords(t *testing.T) {
	state := web.FormState{
		Values: url.Values{"email": {"a@b"}, "password": {"secret"}},
		Errors: map[string]string{"email": "Enter a valid email address."},
	}

	email := render(t, ui.Input(ui.InputProps{Name: "email", Label: "Email", Value: "old@db", State: state}))
	for _, want := range []string{`value="a@b"`, `aria-invalid="true"`, "Enter a valid email address."} {
		if !strings.Contains(email, want) {
			t.Errorf("input lacks %s:\n%s", want, email)
		}
	}

	if fresh := render(t, ui.Input(ui.InputProps{Name: "email", Value: "old@db"})); !strings.Contains(fresh, `value="old@db"`) {
		t.Errorf("fresh input lacks its initial value:\n%s", fresh)
	}

	if pw := render(t, ui.Input(ui.InputProps{Name: "password", State: state, Type: "password"})); strings.Contains(pw, "secret") {
		t.Errorf("password input shows the posted password:\n%s", pw)
	}

	// A checkbox left unticked in a post stays unticked, whatever its default.
	if box := render(t, ui.Checkbox(ui.CheckboxProps{Name: "agree", State: state, Checked: true})); strings.Contains(box, "checked") {
		t.Errorf("checkbox ticked although not posted:\n%s", box)
	}
}

func TestFormGuardsAgainstDoubleSubmit(t *testing.T) {
	form := render(t, ui.Form(ui.FormProps{ID: "login", Action: "/login"}))
	for _, want := range []string{
		`method="post"`, `action="/login"`,
		`data-indicator="login._busy"`,
		`data-on:submit="$login._busy || @post(`,
		web.FormHeader + `&#39;: &#39;login&#39;`, // the form names itself in its requests
		`id="` + web.FormErrorID("login") + `"`,
	} {
		if !strings.Contains(form, want) {
			t.Errorf("form lacks %s:\n%s", want, form)
		}
	}
}

func TestConfirmOpensADialogWhoseFormPostsTheAction(t *testing.T) {
	html := render(t, ui.Confirm(ui.ConfirmProps{ID: "revoke1", Action: "/sessions/1/revoke", Label: "Revoke", Message: "Sure?"}))
	for _, want := range []string{
		`command="show-modal" commandfor="revoke1"`, // the trigger
		`<dialog id="revoke1"`,
		`action="/sessions/1/revoke"`,
		`id="` + web.FormErrorID("revoke1Form") + `"`, // errors show in the dialog
		`type="submit" class="btn danger"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("confirm lacks %s:\n%s", want, html)
		}
	}
}

func TestComboboxServerContract(t *testing.T) {
	// The options request carries the typed text in Datastar's signals.
	r := httptest.NewRequest(http.MethodGet, "/countries?datastar="+url.QueryEscape(`{"country":{"q":"po"},"other":1}`), nil)
	if got := ui.ComboboxQuery(r, "country"); got != "po" {
		t.Errorf("ComboboxQuery = %q, want po", got)
	}

	if got := ui.ComboboxQuery(httptest.NewRequest(http.MethodGet, "/countries", nil), "country"); got != "" {
		t.Errorf("ComboboxQuery without signals = %q, want empty", got)
	}

	// Picking an option sets the hidden value and the visible text.
	list := render(t, ui.ComboboxOptions("country", []ui.Option{{Value: "PL", Label: "Poland"}}))
	for _, want := range []string{`id="country-list"`, `id="country-opt-0"`, `$country._value = &#39;PL&#39;`, `$country.q = &#39;Poland&#39;`} {
		if !strings.Contains(list, want) {
			t.Errorf("options lack %s:\n%s", want, list)
		}
	}

	if empty := render(t, ui.ComboboxOptions("country", nil)); !strings.Contains(empty, "No matches") {
		t.Errorf("an empty result doesn't say so:\n%s", empty)
	}

	// The field posts the value from a hidden input under its name.
	field := render(t, ui.Combobox(ui.ComboboxProps{Name: "country_id", Label: "Country", Value: "PL", ID: "country", Text: "Poland"}))
	if !strings.Contains(field, `type="hidden" name="country_id" value="PL"`) {
		t.Errorf("combobox lacks its hidden input:\n%s", field)
	}

	if strings.Contains(render(t, ui.Combobox(ui.ComboboxProps{Name: "c", ID: "c"})), "No matches") {
		t.Error("a fresh combobox says no matches before any search")
	}
}
