package secure

// Argon2id defaults for PasswordOptions: OWASP's minimum recommendation.
const (
	DefaultArgon2Memory  = 19 * 1024 // KiB (19 MiB)
	DefaultArgon2Time    = 2
	DefaultArgon2Threads = 1
)

// Password length limits (NIST 800-63B), counted in characters. The maximum
// keeps hashing cheap for absurd inputs.
const (
	PasswordMinLen = 8
	PasswordMaxLen = 256
)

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

	// argon2SaltSize and argon2KeySize are the salt and hash lengths in bytes.
	argon2SaltSize = 16
	argon2KeySize  = 32

	// phcParts is the number of "$"-separated parts of a PHC string, counting
	// the empty one before the leading "$".
	phcParts = 6

	// emailPartMinLen is the shortest email local part CheckPassword looks
	// for in a password; shorter ones would reject too much ("al", "jo").
	emailPartMinLen = 3
)

// SecretMinLen is the shortest secret key Signer accepts, in bytes.
const SecretMinLen = 32

// signSeparator joins a signed value's data and MAC.
const signSeparator = "."
