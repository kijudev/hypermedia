package unit

import (
	"testing"

	"hypermedia/pkg/secure"
)

const tokenLen = 43 // 32 bytes as unpadded base64url

func TestToken(t *testing.T) {
	tok := secure.Token()
	if len(tok) != tokenLen || tok == secure.Token() {
		t.Fatalf("token %q", tok)
	}

	if !secure.Equal(secure.HashToken(tok), secure.HashToken(tok)) || secure.Equal(secure.HashToken(tok), secure.HashToken("x")) {
		t.Error("hash comparison")
	}
}

func TestID(t *testing.T) {
	id := secure.ID("usr")

	if !secure.ValidID("usr", id) {
		t.Errorf("%q should be valid", id)
	}

	for _, bad := range []string{id + "a", "ses" + id[3:], "usr_ABCDEFGHIJKLMNOPQRSTUVWXYZ", ""} {
		if secure.ValidID("usr", bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
