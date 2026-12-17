package secure

import (
	"crypto/rand"
	"strings"
)

// ID returns a new public ID with the given type prefix, e.g. ID("usr") ->
// "usr_hd7x2m4kqpz6w3ybn5rtfvc8ja". The prefix makes IDs readable in logs
// and catches mix-ups; the random part reveals no counts or order.
func ID(prefix string) string {
	return prefix + idSeparator + strings.ToLower(rand.Text())
}

// ValidID reports whether s looks like an ID made by ID with this prefix.
// Use it to reject malformed input before querying the database.
func ValidID(prefix, s string) bool {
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
