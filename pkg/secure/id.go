package secure

import (
	"crypto/rand"
	"strings"
)

// GenerateID returns a new public ID with the given type prefix, e.g.
// GenerateID("usr") -> "usr_hd7x2m4kqpz6w3ybn5rtfvc8ja". The prefix makes IDs
// readable in logs and catches mix-ups; the random part reveals no counts or
// order.
func GenerateID(prefix string) string {
	return prefix + idSeparator + strings.ToLower(rand.Text())
}

// CheckID reports whether s looks like an ID made by GenerateID with this
// prefix. Use it to reject malformed input before querying the database.
func CheckID(prefix, s string) bool {
	rest, ok := strings.CutPrefix(s, prefix+idSeparator)
	if !ok || len(rest) != idRandLen {
		return false
	}

	for _, c := range rest {
		if !strings.ContainsRune(idAlphabet, c) {
			return false
		}
	}

	return true
}
