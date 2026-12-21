package unit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

	if err := ui.FormError().Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	for _, want := range []string{
		`id="` + web.FieldErrorID("items.0.name") + `"`,
		`id="` + web.FormErrorID + `"`,
		`class="` + web.ErrorSlotClass + `"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("slots lack %s:\n%s", want, html)
		}
	}
}

func TestStaticServesKitFiles(t *testing.T) {
	for _, name := range []string{"ui.css", "datastar.js"} {
		rec := httptest.NewRecorder()
		ui.Static().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ui.Asset(name), nil))

		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Errorf("%s: status %d, %d bytes", name, rec.Code, rec.Body.Len())
		}
	}
}
