package unit

import (
	"testing"

	"hypermedia/pkg/secure"
)

const tokenLen = 43 // 32 bytes as unpadded base64url

func TestToken(t *testing.T) {
	tok := secure.GenerateToken()
	if len(tok) != tokenLen || tok == secure.GenerateToken() {
		t.Fatalf("token %q", tok)
	}

	if !secure.CompareHashes(secure.HashToken(tok), secure.HashToken(tok)) || secure.CompareHashes(secure.HashToken(tok), secure.HashToken("x")) {
		t.Error("hash comparison")
	}
}

func TestID(t *testing.T) {
	id := secure.GenerateID("usr")

	if !secure.CheckID("usr", id) {
		t.Errorf("%q should be valid", id)
	}

	for _, bad := range []string{id + "a", "ses" + id[3:], "usr_ABCDEFGHIJKLMNOPQRSTUVWXYZ", ""} {
		if secure.CheckID("usr", bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
