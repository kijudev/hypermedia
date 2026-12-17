package secure

const (
	// TokenSize is the number of random bytes in a token (256 bits).
	TokenSize = 32

	// idSeparator joins an ID's prefix and random part.
	idSeparator = "_"

	// idRandLen is the length of rand.Text: 26 base32 characters, 128 bits.
	idRandLen = 26

	// idAlphabet is lowercase base32 (RFC 4648), the characters of an ID's
	// random part.
	idAlphabet = "abcdefghijklmnopqrstuvwxyz234567"
)
