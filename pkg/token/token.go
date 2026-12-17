// Package token makes secret random tokens (session cookies, reset links,
// API keys) and the hashes that are stored in their place.
//
// The token goes to the user; only its hash is stored, so a leaked database
// can't be used to act as anyone.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// Size is the number of random bytes in a token (256 bits).
const Size = 32

// New returns a random token: Size bytes as unpadded base64url (43 chars),
// safe in cookies and URLs.
func New() string {
	b := make([]byte, Size)
	rand.Read(b) // never fails; see crypto/rand

	return base64.RawURLEncoding.EncodeToString(b)
}

// Hash returns the SHA-256 of a token, for storage and lookup. A plain hash
// is enough because tokens are long and random; passwords need the
// password package instead.
func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}

// Equal compares two hashes in constant time.
func Equal(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}
