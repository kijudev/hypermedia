package unit

import (
	"errors"
	"strings"
	"testing"
	"time"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/env"
)

func TestDotenvParse(t *testing.T) {
	in := `# comment
export A=plain value # trailing comment
B='literal # $x'
C="line\nnext"
EMPTY=
`
	vars, err := env.ParseDotenv(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{"A": "plain value", "B": "literal # $x", "C": "line\nnext", "EMPTY": ""}
	for k, v := range want {
		if vars[k] != v {
			t.Errorf("%s = %q, want %q", k, vars[k], v)
		}
	}

	if _, err := env.ParseDotenv(strings.NewReader(`D="open`)); err == nil {
		t.Error("unterminated quote should fail")
	}
}

type mode string

func TestLookupsCollectEveryError(t *testing.T) {
	src := env.LoadFromMap(map[string]string{
		"PORT": "abc", "MODE": "staging", "TIMEOUT": "5s", "BLANK": "  ",
	})

	if got := src.Duration("TIMEOUT", 0); got != 5*time.Second {
		t.Errorf("TIMEOUT = %v", got)
	}

	if got := src.String("BLANK", "def"); got != "def" {
		t.Errorf("blank should count as unset, got %q", got)
	}

	src.Int("PORT", 1)
	env.OneOf(src, "MODE", mode("dev"), "dev", "prod")
	src.Required("SECRET")

	err := src.Err()
	if !apperr.Is(err, apperr.KindInternal) || !errors.Is(err, env.ErrRequired) || !errors.Is(err, env.ErrInt) {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, key := range []string{"PORT", "MODE", "SECRET"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error doesn't mention %s: %v", key, err)
		}
	}

	if env.LoadFromMap(nil).Err() != nil {
		t.Error("no problems should mean nil")
	}
}
