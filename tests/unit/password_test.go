package unit

import (
	"errors"
	"strings"
	"testing"

	"hypermedia/pkg/secure"
)

// cheap keeps tests fast; production uses the defaults.
var cheap = secure.PasswordOptions{Memory: 64, Time: 1, Threads: 1}

func TestPasswordHashVerify(t *testing.T) {
	p := secure.NewPasswords(cheap)
	hash := p.Hash("correct horse battery")

	if !strings.HasPrefix(hash, "$argon2id$v=19$m=64,t=1,p=1$") || hash == p.Hash("correct horse battery") {
		t.Fatalf("hash %q: want PHC with a fresh salt", hash)
	}

	if ok, rehash, err := p.Verify("correct horse battery", hash); !ok || rehash || err != nil {
		t.Errorf("right password: ok=%v rehash=%v err=%v", ok, rehash, err)
	}

	if ok, _, _ := p.Verify("wrong", hash); ok {
		t.Error("wrong password accepted")
	}

	stronger := secure.NewPasswords(secure.PasswordOptions{Memory: 128, Time: 1, Threads: 1})
	if ok, rehash, _ := stronger.Verify("correct horse battery", hash); !ok || !rehash {
		t.Errorf("old params: want ok and rehash, got ok=%v rehash=%v", ok, rehash)
	}

	if _, _, err := p.Verify("x", "$argon2id$garbage"); !errors.Is(err, secure.ErrPasswordHash) {
		t.Errorf("malformed hash: %v", err)
	}
}

func TestCheckPassword(t *testing.T) {
	cases := []struct{ pw, email, code string }{
		{"correct horse battery", "ada@example.com", ""},
		{"short", "ada@example.com", "min_len"},
		{strings.Repeat("x", secure.PasswordMaxLen+1), "ada@example.com", "max_len"},
		{"Password1", "ada@example.com", "common"}, // case-insensitive,
		{"lovelace-rocks-2026", "lovelace@example.com", "contains_email"},
		{"jo-is-my-name!", "jo@example.com", ""}, // local part too short to check
	}

	for _, c := range cases {
		if code, _ := secure.CheckPassword(c.pw, c.email); code != c.code {
			t.Errorf("CheckPassword(%q, %q) = %q, want %q", c.pw, c.email, code, c.code)
		}
	}
}
