package unit

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hypermedia/pkg/logging"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/web"
)

const testMaxBody = 8

func TestMiddlewareRecoversAndLogsWithRequestID(t *testing.T) {
	var logs bytes.Buffer
	log := logging.New(logging.Options{Format: logging.FormatJSON, Out: &logs})

	var seenID string
	h := web.RequestID(web.AccessLog(log)(web.Recover(log)(web.SecureHeaders(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seenID = web.RequestIDFrom(r.Context())

			panic("boom")
		}),
	))))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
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
