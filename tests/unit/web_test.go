package unit

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/web"
)

const testMaxBody = 8

func TestMiddlewareRecoversAndLogsWithRequestID(t *testing.T) {
	var logs bytes.Buffer
	log := logging.NewLogger(logging.Options{Format: logging.FormatJSON, Out: &logs})

	var seenID string
	var rendered error
	render := func(w http.ResponseWriter, r *http.Request, err error) {
		rendered = err
		w.WriteHeader(web.Status(err))
	}

	h := web.RequestID(web.AccessLog(log)(web.Recover(log, render)(web.SecureHeaders(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seenID = web.RequestIDFrom(r.Context())

			panic("boom")
		}),
	))))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError || !errors.Is(rendered, web.ErrPanic) {
		t.Errorf("status %d, rendered %v; want 500 via render with ErrPanic", rec.Code, rendered)
	}

	id := rec.Header().Get("X-Request-Id")
	if !secure.CheckID("req", id) || id != seenID {
		t.Errorf("request id header %q, handler saw %q", id, seenID)
	}

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("secure headers missing")
	}

	out := logs.String()
	if !strings.Contains(out, `"msg":"handler panicked"`) || !strings.Contains(out, `"status":500`) ||
		strings.Count(out, `"request_id":"`+id+`"`) != 2 {
		t.Errorf("want panic and access lines with request_id, got:\n%s", out)
	}
}

func TestMaxBodyLimitsReads(t *testing.T) {
	var readErr error
	h := web.MaxBody(testMaxBody)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, readErr = io.ReadAll(r.Body)
	}))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("more than eight bytes")))

	var tooLarge *http.MaxBytesError
	if !errors.As(readErr, &tooLarge) {
		t.Errorf("want *http.MaxBytesError, got %v", readErr)
	}
}

func TestErrorStatusAndJSON(t *testing.T) {
	invalid := apperr.Invalid("Fix it.", apperr.Field("email", "taken"))

	cases := []struct {
		err    error
		status int
		msg    string
	}{
		{invalid, http.StatusUnprocessableEntity, "Fix it."},
		{apperr.NotFound(""), http.StatusNotFound, "Not found."},
		{errors.New("db: connection refused"), http.StatusInternalServerError, "Something went wrong. Please try again."},
	}

	for _, c := range cases {
		if s, m := web.Status(c.err), web.Message(c.err); s != c.status || m != c.msg {
			t.Errorf("%v: got %d %q, want %d %q", c.err, s, m, c.status, c.msg)
		}
	}

	rec := httptest.NewRecorder()
	web.WriteJSONError(rec, invalid)

	want := `{"kind":"invalid","message":"Fix it.","fields":[{"field":"email","code":"taken"}]}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusUnprocessableEntity || got != want {
		t.Errorf("json: %d %s", rec.Code, got)
	}
}

func TestAssetsHashedURLsAndCaching(t *testing.T) {
	assets := web.NewAssets(fstest.MapFS{
		"app.css":      {Data: []byte("body{}")},
		"img/logo.svg": {Data: []byte("<svg/>")},
	}, "/static/")

	url := assets.URL("app.css")
	if !strings.HasPrefix(url, "/static/app.css?v=") {
		t.Fatalf("URL = %q, want a hashed /static/app.css", url)
	}

	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		assets.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

		return rec
	}

	// The current hash is cached for good; no or an old hash revalidates.
	for target, wantCache := range map[string]string{
		url:                        "immutable",
		"/static/app.css":          "no-cache",
		"/static/app.css?v=old":    "no-cache",
		assets.URL("img/logo.svg"): "immutable",
	} {
		rec := get(target)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Cache-Control"), wantCache) {
			t.Errorf("%s: status %d, Cache-Control %q, want 200 and %q", target, rec.Code, rec.Header().Get("Cache-Control"), wantCache)
		}
	}

	// Only known files: no directory listings, no unknown names.
	for _, target := range []string{"/static/", "/static/img/", "/static/nope.css"} {
		if rec := get(target); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, rec.Code)
		}
	}

	if got := assets.URL("nope.css"); got != "/static/nope.css" {
		t.Errorf("unknown URL = %q, want it unhashed", got)
	}
}
