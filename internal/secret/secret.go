// Package secret encrypts platform tokens before they reach the database.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

type Box struct{ aead cipher.AEAD }

// New takes a base64 key of 32 bytes: openssl rand -base64 32
func New(key string) (*Box, error) {
	raw, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("ENCRYPTION_KEY must be 32 bytes in base64")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead}, nil
}

// Seal binds the value to context (the owning row), so a ciphertext copied to
// another row does not decrypt.
func (b *Box) Seal(plain, context string) []byte {
	return b.aead.Seal(nil, nil, []byte(plain), []byte(context))
}

func (b *Box) Open(sealed []byte, context string) (string, error) {
	plain, err := b.aead.Open(nil, nil, sealed, []byte(context))
	return string(plain), err
}

// Random returns an unguessable URL-safe token.
func Random() string {
	raw := make([]byte, 32)
	rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}
