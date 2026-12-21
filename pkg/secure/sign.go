package secure

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

// ErrSecretTooShort is NewSigner's error for a secret under SecretMinLen.
var ErrSecretTooShort = errors.New("secure: secret key too short")

// Signer signs short values with HMAC-SHA256, so they can travel through
// the client (cookies, links) and come back unchanged. The key is derived
// from the secret for one purpose: a value signed for "flash" doesn't
// verify as anything else.
type Signer struct {
	key []byte
}

// NewSigner derives purpose's key from secret, which must be at least
// SecretMinLen bytes.
func NewSigner(secret []byte, purpose string) (*Signer, error) {
	if len(secret) < SecretMinLen {
		return nil, ErrSecretTooShort
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(purpose))

	return &Signer{key: mac.Sum(nil)}, nil
}

// Sign returns data and its MAC as URL- and cookie-safe text. data is only
// signed, not encrypted: anyone can read it.
func (s *Signer) Sign(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data) + signSeparator + base64.RawURLEncoding.EncodeToString(s.mac(data))
}

// Verify returns the data of a value from Sign, and whether it is intact.
func (s *Signer) Verify(signed string) ([]byte, bool) {
	encData, encMAC, ok := strings.Cut(signed, signSeparator)
	if !ok {
		return nil, false
	}

	data, err := base64.RawURLEncoding.DecodeString(encData)
	if err != nil {
		return nil, false
	}

	mac, err := base64.RawURLEncoding.DecodeString(encMAC)
	if err != nil || !hmac.Equal(mac, s.mac(data)) {
		return nil, false
	}

	return data, true
}

func (s *Signer) mac(data []byte) []byte {
	m := hmac.New(sha256.New, s.key)
	m.Write(data)

	return m.Sum(nil)
}
