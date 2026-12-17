package secure

import (
	"crypto/rand"
	"strings"
)

// idRandLen is the length of rand.Text: 26 base32 characters, 128 bits.
const idRandLen = 26

// ID returns a new public ID with the given type prefix, e.g. ID("usr") ->
// "usr_hd7x2m4kqpz6w3ybn5rtfvc8ja". The prefix makes IDs readable in logs
// and catches mix-ups; the random part reveals no counts or order.
func ID(prefix string) string {
	return prefix + "_" + strings.ToLower(rand.Text())
}

// ValidID reports whether s looks like an ID made by ID with this prefix.
// Use it to reject malformed input before querying the database.
func ValidID(prefix, s string) bool {
	rest, ok := strings.CutPrefix(s, prefix+"_")
	if !ok || len(rest) != idRandLen {
		return false
	}

	for _, c := range rest {
		if (c < 'a' || c > 'z') && (c < '2' || c > '7') {
			return false
		}
	}

	return true
}
