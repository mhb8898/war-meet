package shortid

import (
	"crypto/rand"
	"errors"
)

var ErrCollision = errors.New("shortid: collision")

const (
	// Length of generated IDs (8 chars = short shareable links).
	Length = 8
	// Alphabet is URL-safe: A-Za-z0-9-_ (no ambiguous chars).
	Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
)

var alphabetBytes = []byte(Alphabet)

// Generate returns a new random URL-safe ID of Length characters.
func Generate() (string, error) {
	b := make([]byte, Length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = alphabetBytes[int(b[i])%len(alphabetBytes)]
	}
	return string(b), nil
}
