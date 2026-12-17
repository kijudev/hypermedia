// Package id makes prefixed random IDs like "usr_hd7x2m4kqpz6w3ybn5rtfvc8ja":
// a short type prefix, an underscore and 128 random bits in lowercase base32.
//
// The prefix makes IDs readable in logs and catches mix-ups between types.
// IDs are random, so they don't reveal counts or order and are safe to show.
package id

import (
	"crypto/rand"
	"strings"
)

// randLen is the length of rand.Text: 26 base32 characters, 128 bits.
const randLen = 26

// New returns a new ID with the given prefix, e.g. New("usr").
func New(prefix string) string {
	return prefix + "_" + strings.ToLower(rand.Text())
}

// Valid reports whether s looks like an ID made by New with this prefix.
// Use it to reject malformed input before querying the database.
func Valid(prefix, s string) bool {
	rest, ok := strings.CutPrefix(s, prefix+"_")
	if !ok || len(rest) != randLen {
		return false
	}

	for _, c := range rest {
		if (c < 'a' || c > 'z') && (c < '2' || c > '7') {
			return false
		}
	}

	return true
}
