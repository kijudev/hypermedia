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
	TokenSize      = 32
	idSeparator    = "_"
	idRandLen      = 26
	idAlphabet     = "abcdefghijklmnopqrstuvwxyz234567"
	argon2SaltSize = 16
	argon2KeySize  = 32

	// phcParts is the number of "$"-separated parts of a PHC string, counting
	// the empty one before the leading "$".
	phcParts = 6

	// emailPartMinLen is the shortest email local part CheckPassword looks
	// for in a password; shorter ones would reject too much ("al", "jo").
	emailPartMinLen = 3
)

const SecretMinLen = 32

const signSeparator = "."
