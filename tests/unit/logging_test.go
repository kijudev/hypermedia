package unit

import (
	"bytes"
	"strings"
	"testing"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/logging"
)

func TestModuleLevelsAndContextAttrs(t *testing.T) {
	levels, err := logging.ParseLevels("info,jobs=trace")
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	root := logging.NewLogger(logging.Options{Format: logging.FormatText, Levels: levels, Out: &buf})
	jobsLog := logging.Module(root, "jobs")
	ctx := logging.WithAttrs(t.Context(), "request_id", "r1")

	root.DebugContext(ctx, "hidden")
	logging.Trace(ctx, jobsLog, "shown")
	jobsLog.ErrorContext(ctx, "failed", logging.Err(apperr.NotFound("x")))

	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Error("root debug should be filtered at info")
	}

	for _, want := range []string{"level=TRACE", "module=jobs", "request_id=r1", "error.kind=not_found"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
