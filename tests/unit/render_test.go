package unit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/validate"
	"hypermedia/pkg/web"
)

// testErrorPage renders "<status>: <message>" as the HTML error page.
func testErrorPage(_ *http.Request, status int, message, _ string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, "%d: %s", status, message)

		return err
	})
}

func newRenderer() *web.Renderer {
	return web.NewRenderer(web.RendererOptions{ErrorPage: testErrorPage, Logger: quietLog()})
}

func datastarRequest(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("Datastar-Request", "true")

	return r
}

func TestRendererErrorForEachClient(t *testing.T) {
	rn := newRenderer()
	invalid := apperr.Invalid("Fix <it>.", apperr.Field("items.0.email", validate.CodeTaken))

	// Datastar: 200, filling the form slot and the field slot by contents;
	// the id selector survives dots, the text is escaped.
	rec := httptest.NewRecorder()
	rn.Error(rec, datastarRequest(http.MethodPost, "/"), invalid)

	body := rec.Body.String()
	for _, want := range []string{
		`selector [id="` + web.FormErrorID("") + `"]`, "Fix &lt;it&gt;.",
		`selector [id="` + web.FieldErrorID("items.0.email") + `"]`, "This is already taken.",
		"mode inner",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("datastar patch lacks %q:\n%s", want, body)
		}
	}

	if rec.Code != http.StatusOK {
		t.Errorf("datastar status %d, want 200", rec.Code)
	}

	// Browser: real status and the error page.
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept", "text/html")

	rec = httptest.NewRecorder()
	rn.Error(rec, r, apperr.NotFound("Gone."))

	if rec.Code != http.StatusNotFound || rec.Body.String() != "404: Gone." {
		t.Errorf("html: %d %q", rec.Code, rec.Body.String())
	}

	// Anything else: JSON.
	rec = httptest.NewRecorder()
	rn.Error(rec, httptest.NewRequest(http.MethodGet, "/", nil), invalid)

	if rec.Code != http.StatusUnprocessableEntity || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Errorf("json: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestRendererRedirect(t *testing.T) {
	rn := newRenderer()

	rec := httptest.NewRecorder()
	rn.Redirect(rec, httptest.NewRequest(http.MethodPost, "/login", nil), "/")

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Errorf("plain: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	rec = httptest.NewRecorder()
	rn.Redirect(rec, datastarRequest(http.MethodPost, "/login"), "/")

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "window.location") {
		t.Errorf("datastar: %d %s", rec.Code, rec.Body.String())
	}
}

func TestEveryFieldCodeHasAMessage(t *testing.T) {
	codes := []string{
		validate.CodeRequired, validate.CodeMinLen, validate.CodeMaxLen, validate.CodeEmail,
		validate.CodeOneOf, validate.CodeMin, validate.CodeMax, validate.CodeMinItems,
		validate.CodeMaxItems, validate.CodeTaken, validate.CodeIncorrect,
		secure.CodeCommonPassword, secure.CodeContainsEmail,
	}

	fallback := web.FieldMessage(apperr.Field("x", "no_such_code"))

	for _, code := range codes {
		if msg := web.FieldMessage(apperr.Field("x", code, "min", 1, "max", 2, "allowed", []string{"a"})); msg == fallback {
			t.Errorf("code %q has no message", code)
		}
	}
}

func TestServerStartsAndShutsDown(t *testing.T) {
	ctx := t.Context()

	srv := web.NewServer(web.ServerOptions{
		Addr:    "127.0.0.1:0",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") }),
		Logger:  quietLog(),
	})

	if err := srv.Start(ctx); err != nil {
		t.Fatal(err)
	}

	res, err := http.Get("http://" + srv.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	body, _ := io.ReadAll(res.Body)
	res.Body.Close()

	if string(body) != "ok" {
		t.Errorf("body %q", body)
	}

	// A taken port fails Start, not later.
	taken := web.NewServer(web.ServerOptions{Addr: srv.Addr().String(), Handler: http.NotFoundHandler(), Logger: quietLog()})
	if err := taken.Start(ctx); err == nil {
		t.Error("Start on a taken port should fail")
	}

	if err := srv.Shutdown(ctx); err != nil {
		t.Errorf("shutdown: %v", err)
	}
}

func TestRendererFormErrorRendersTheFormAgainWithoutJS(t *testing.T) {
	rn := newRenderer()
	invalid := apperr.Invalid("Fix it.", apperr.Field("email", validate.CodeEmail))

	page := func(f web.FormState) templ.Component {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := fmt.Fprintf(w, "posted=%t email=%s msg=%s err=%s", f.Posted(), f.Value("email"), f.Message, f.Error("email"))

			return err
		})
	}

	post := func(r *http.Request, err error) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		rn.FormError(rec, r, err, page)

		return rec
	}

	// Plain post: the page again, with the values and messages, real status.
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("email=bad"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", "text/html")
	_ = r.ParseForm()

	rec := post(r, invalid)
	want := "posted=true email=bad msg=Fix it. err=" + web.FieldMessage(apperr.Field("email", validate.CodeEmail))
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want {
		t.Errorf("plain post: %d %q, want 422 %q", rec.Code, rec.Body.String(), want)
	}

	// Datastar: the usual slot patches.
	if rec := post(datastarRequest(http.MethodPost, "/"), invalid); !strings.Contains(rec.Body.String(), "datastar-patch-elements") {
		t.Errorf("datastar post got no patches:\n%s", rec.Body.String())
	}

	// Server errors still get the error page.
	if rec := post(r, errors.New("boom")); rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "posted=") {
		t.Errorf("server error: %d %q, want 500 and the error page", rec.Code, rec.Body.String())
	}
}

func TestRendererErrorStaysInTheFormNamedInTheHeader(t *testing.T) {
	r := datastarRequest(http.MethodPost, "/")
	r.Header.Set(web.FormHeader, "login")

	rec := httptest.NewRecorder()
	newRenderer().Error(rec, r, apperr.Invalid("Nope."))

	// Only that form's slots are cleared: other forms keep their messages.
	for _, want := range []string{`selector [id="login"] .error-slot`, `selector [id="` + web.FormErrorID("login") + `"]`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("patch lacks %s:\n%s", want, rec.Body.String())
		}
	}
}

func TestRendererCloseDialog(t *testing.T) {
	rn := newRenderer()
	row := templ.Raw(`<tr id="row-1"></tr>`)

	// Datastar: the patches, then a script closing the dialog.
	rec := httptest.NewRecorder()
	rn.CloseDialog(rec, datastarRequest(http.MethodPost, "/"), "editUser", "/users", row)

	body := rec.Body.String()
	patch, closing := strings.Index(body, `id="row-1"`), strings.Index(body, `getElementById("editUser")?.close()`)
	if patch < 0 || closing < patch {
		t.Errorf("want the row patch, then the close script:\n%s", body)
	}

	// Plain post: no dialog was open, so a redirect.
	rec = httptest.NewRecorder()
	rn.CloseDialog(rec, httptest.NewRequest(http.MethodPost, "/", nil), "editUser", "/users", row)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/users" {
		t.Errorf("plain post: %d to %q, want 303 to /users", rec.Code, rec.Header().Get("Location"))
	}
}
