package secure

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// TokenSize is the number of random bytes in a token (256 bits).
const TokenSize = 32

// Token returns a secret random token: TokenSize bytes as unpadded base64url
// (43 chars), safe in cookies and URLs. Give it to the user; store only
// HashToken of it, so a leaked database can't be used to act as anyone.
func Token() string {
	b := make([]byte, TokenSize)
	rand.Read(b) // never fails; see crypto/rand

	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken returns the SHA-256 of a token, for storage and lookup. A plain
// hash is enough because tokens are long and random; passwords need the
// password package instead.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}

// Equal compares two hashes in constant time.
func Equal(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}
