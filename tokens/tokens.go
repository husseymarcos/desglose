// Package tokens mints the random tokens behind public links. A
// proposal token is 32 random bytes hex-encoded (64 chars, 256 bits),
// well over the 128 bits the spec asks for.
package tokens

import (
	"crypto/rand"
	"encoding/hex"
)

// New returns a fresh token: 32 random bytes as 64 hex characters.
func New() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
