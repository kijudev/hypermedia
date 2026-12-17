package secure

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"hypermedia/pkg/validate"
)

// Field error codes of CheckPassword, next to the validate.Code* ones.
const (
	CodeCommonPassword = "common"         // on a list of common passwords
	CodeContainsEmail  = "contains_email" // contains the email's local part
)

// ErrPasswordHash is returned by Verify for a stored hash it can't parse.
var ErrPasswordHash = errors.New("secure: malformed password hash")

// PasswordOptions are the Argon2id parameters for new hashes. Zero values
// get the OWASP defaults (DefaultArgon2*).
type PasswordOptions struct {
	Memory  uint32 // KiB; DefaultArgon2Memory
	Time    uint32 // passes; DefaultArgon2Time
	Threads uint8  // DefaultArgon2Threads
}

func (o PasswordOptions) withDefaults() PasswordOptions {
	if o.Memory == 0 {
		o.Memory = DefaultArgon2Memory
	}

	if o.Time == 0 {
		o.Time = DefaultArgon2Time
	}

	if o.Threads == 0 {
		o.Threads = DefaultArgon2Threads
	}

	return o
}

// Passwords hashes and verifies passwords with Argon2id. Hashes are PHC
// strings that carry their own parameters, so changing PasswordOptions
// keeps old hashes working; Verify reports them as needing a rehash.
type Passwords struct {
	opts PasswordOptions
}

func NewPasswords(opts PasswordOptions) *Passwords {
	return &Passwords{opts: opts.withDefaults()}
}

// Hash returns a PHC string with a fresh random salt:
// $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>.
func (p *Passwords) Hash(password string) string {
	salt := make([]byte, argon2SaltSize)
	rand.Read(salt) // never fails; see crypto/rand

	key := argon2.IDKey([]byte(password), salt, p.opts.Time, p.opts.Memory, p.opts.Threads, argon2KeySize)

	return encodePHC(p.opts, salt, key)
}

// Verify checks password against a hash from Hash, in constant time.
// needsRehash is true when the hash was made with other parameters than
// the current ones: after a successful login, store Hash(password) again.
func (p *Passwords) Verify(password, hash string) (ok, needsRehash bool, err error) {
	opts, salt, key, err := decodePHC(hash)
	if err != nil {
		return false, false, err
	}

	got := argon2.IDKey([]byte(password), salt, opts.Time, opts.Memory, opts.Threads, uint32(len(key)))
	if subtle.ConstantTimeCompare(got, key) != 1 {
		return false, false, nil
	}

	return true, opts != p.opts || len(key) != argon2KeySize, nil
}

func encodePHC(o PasswordOptions, salt, key []byte) string {
	b64 := base64.RawStdEncoding

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, o.Memory, o.Time, o.Threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

func decodePHC(hash string) (o PasswordOptions, salt, key []byte, err error) {
	// "", "argon2id", "v=19", "m=...,t=...,p=...", salt, key
	parts := strings.Split(hash, "$")
	if len(parts) != phcParts || parts[1] != "argon2id" {
		return o, nil, nil, ErrPasswordHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return o, nil, nil, ErrPasswordHash
	}

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &o.Memory, &o.Time, &o.Threads); err != nil {
		return o, nil, nil, ErrPasswordHash
	}

	b64 := base64.RawStdEncoding

	salt, err = b64.DecodeString(parts[4])
	if err != nil {
		return o, nil, nil, ErrPasswordHash
	}

	key, err = b64.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return o, nil, nil, ErrPasswordHash
	}

	return o, salt, key, nil
}

//go:embed common_passwords.txt
var commonPasswordsFile string

// commonPasswords is the blocklist as a set, built on first use.
var commonPasswords = sync.OnceValue(func() map[string]struct{} {
	set := map[string]struct{}{}

	sc := bufio.NewScanner(strings.NewReader(commonPasswordsFile))
	for sc.Scan() {
		if line := sc.Text(); line != "" && !strings.HasPrefix(line, "#") {
			set[line] = struct{}{}
		}
	}

	return set
})

// CheckPassword applies the password policy (NIST 800-63B): length only,
// no composition rules, not a common password, not containing the email's
// local part. It returns "" if the password is fine, else a validation code
// with params, ready for validate:
//
//	code, params := secure.CheckPassword(in.Password, in.Email)
//	v.Check(code == "", "password", code, params...)
//
// Codes: validate.CodeMinLen (min), validate.CodeMaxLen (max),
// CodeCommonPassword, CodeContainsEmail.
func CheckPassword(password, email string) (code string, params []any) {
	n := utf8.RuneCountInString(password)

	switch {
	case n < PasswordMinLen:
		return validate.CodeMinLen, []any{"min", PasswordMinLen}
	case n > PasswordMaxLen:
		return validate.CodeMaxLen, []any{"max", PasswordMaxLen}
	}

	lower := strings.ToLower(password)

	if _, ok := commonPasswords()[lower]; ok {
		return CodeCommonPassword, nil
	}

	local, _, _ := strings.Cut(strings.ToLower(email), "@")
	if utf8.RuneCountInString(local) >= emailPartMinLen && strings.Contains(lower, local) {
		return CodeContainsEmail, nil
	}

	return "", nil
}
