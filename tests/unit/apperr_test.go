package unit

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"hypermedia/pkg/apperr"
)

func TestKindThroughWrapping(t *testing.T) {
	err := fmt.Errorf("posts.get: %w", apperr.NotFound("Post not found.").Wrap(sql.ErrNoRows))

	if apperr.KindOf(err) != apperr.KindNotFound {
		t.Errorf("kind = %v", apperr.KindOf(err))
	}

	if !errors.Is(err, sql.ErrNoRows) {
		t.Error("cause should stay reachable")
	}

	if apperr.KindOf(errors.New("plain")) != apperr.KindInternal {
		t.Error("unknown errors must count as internal")
	}
}

func TestWrapDoesNotMutateShared(t *testing.T) {
	shared := apperr.NotFound("x")
	_ = shared.Wrap(sql.ErrNoRows)

	if shared.Err != nil {
		t.Error("Wrap changed the shared error")
	}
}

func TestFieldErrorsJSON(t *testing.T) {
	got, err := json.Marshal([]apperr.FieldError{
		apperr.Field("email", "required"),
		apperr.Field("name", "min_len", "min", 3),
	})
	if err != nil {
		t.Fatal(err)
	}

	want := `[{"field":"email","code":"required"},{"field":"name","code":"min_len","params":{"min":3}}]`
	if string(got) != want {
		t.Errorf("got %s", got)
	}
}
