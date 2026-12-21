package unit

import (
	"errors"
	"strings"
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

func TestSignerDetectsChanges(t *testing.T) {
	secret := []byte(strings.Repeat("s", secure.SecretMinLen))
	flash, _ := secure.NewSigner(secret, "flash")
	other, _ := secure.NewSigner(secret, "other")

	signed := flash.Sign([]byte("hello"))
	if data, ok := flash.Verify(signed); !ok || string(data) != "hello" {
		t.Fatalf("Verify = %q, %v; want hello, true", data, ok)
	}

	for name, s := range map[string]string{
		"changed data":  "x" + signed[1:],
		"cut":           signed[:len(signed)-2],
		"no separator":  strings.ReplaceAll(signed, ".", ""),
		"other purpose": other.Sign([]byte("hello")),
	} {
		if _, ok := flash.Verify(s); ok {
			t.Errorf("%s: verified", name)
		}
	}

	if _, err := secure.NewSigner([]byte("short"), "flash"); !errors.Is(err, secure.ErrSecretTooShort) {
		t.Errorf("short secret: err = %v", err)
	}
}
