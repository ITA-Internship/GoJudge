// Package pagetoken seals and opens the opaque page tokens of keyset
// pagination (SPEC-F02 §6 and FR-10; the same design as SPEC-F08).
//
// A token carries a cursor that the server issued. The client cannot read,
// change or build one: the payload is encrypted and authenticated with
// AES-256-GCM under a server key. Each token is also bound to
//   - a purpose, so that a token of one endpoint is rejected by another;
//   - a binding value, for example the normalised search of the request
//     that issued it, so that it is rejected when used with another search.
//
// Purpose and binding are not stored in the token. They are passed as GCM
// additional authenticated data, so a token opens only with exactly the
// same purpose and binding it was sealed with.
//
// Sealing is deterministic: the same payload, purpose and binding always
// give the same token. The GCM nonce is derived from them with HMAC-SHA256
// under a separate key (a synthetic nonce), so it is unique for every
// distinct input. A response that carries a token is then the same for
// the same page, and its ETag stays valid (SPEC-F02 FR-14). The only thing
// this reveals is that two tokens hold the same cursor.
package pagetoken

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// KeySize is the length of the server key in bytes (AES-256).
const KeySize = 32

// MaxTokenLength bounds the length of a token that Open accepts, so that a
// request cannot make the server decode an arbitrarily large value. It is
// far above the longest token the catalogue issues (about 700 characters
// for a 120-character title of 4-byte characters).
const MaxTokenLength = 2048

// ErrInvalidToken means the token was not issued by this server with this
// purpose and binding: it is damaged, changed, built by the client, too
// long, sealed with another key, or used with another binding. Callers
// answer 400 validation_error and must not tell the client which case it
// was.
var ErrInvalidToken = errors.New("invalid page token")

// encoding is URL-safe base64 without padding, so a token needs no escaping
// in a query string.
var encoding = base64.RawURLEncoding

// Codec seals and opens page tokens with one server key. It is safe for
// concurrent use.
type Codec struct {
	aead     cipher.AEAD
	nonceKey []byte
}

// nonceKeyLabel derives the nonce key from the server key, so one
// configured secret serves both uses and they never share a key.
const nonceKeyLabel = "gojudge pagetoken nonce key v1"

// New returns a Codec for key, which must be KeySize bytes of secret random
// data. Every API instance must use the same key, or tokens issued by one
// instance are rejected by another. Changing the key invalidates all issued
// tokens (clients get 400 and restart from the first page).
func New(key []byte) (*Codec, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("pagetoken: key must be %d bytes, got %d", KeySize, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("pagetoken: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("pagetoken: %w", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(nonceKeyLabel))
	return &Codec{aead: aead, nonceKey: mac.Sum(nil)}, nil
}

// Seal encrypts payload into a token for purpose and binding. It is
// deterministic: equal inputs give equal tokens (see the package comment).
func (c *Codec) Seal(purpose, binding string, payload []byte) string {
	aad := additionalData(purpose, binding)
	nonce := c.nonce(aad, payload)
	sealed := c.aead.Seal(nonce, nonce, payload, aad)
	return encoding.EncodeToString(sealed)
}

// nonce derives the GCM nonce from the additional data and the payload.
// The length of aad is written first, so two different (aad, payload)
// pairs never hash the same bytes. Distinct inputs then get distinct
// nonces, except with negligible probability (a 96-bit HMAC collision).
func (c *Codec) nonce(aad, payload []byte) []byte {
	mac := hmac.New(sha256.New, c.nonceKey)
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(aad)))
	mac.Write(n[:])
	mac.Write(aad)
	mac.Write(payload)
	return mac.Sum(nil)[:c.aead.NonceSize()]
}

// Open checks and decrypts token. It returns the payload only when token
// was sealed by Seal with the same key, purpose and binding. Every other
// case returns ErrInvalidToken and no payload.
func (c *Codec) Open(purpose, binding, token string) ([]byte, error) {
	if token == "" || len(token) > MaxTokenLength {
		return nil, ErrInvalidToken
	}
	sealed, err := encoding.DecodeString(token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	nonceSize := c.aead.NonceSize()
	if len(sealed) < nonceSize+c.aead.Overhead() {
		return nil, ErrInvalidToken
	}
	nonce, ciphertext := sealed[:nonceSize], sealed[nonceSize:]
	payload, err := c.aead.Open(nil, nonce, ciphertext, additionalData(purpose, binding))
	if err != nil {
		return nil, ErrInvalidToken
	}
	return payload, nil
}

// additionalData joins purpose and binding unambiguously: the purpose is a
// fixed name chosen by the server and must not contain NUL, so the first
// NUL always ends it.
func additionalData(purpose, binding string) []byte {
	if strings.ContainsRune(purpose, 0) {
		panic("pagetoken: purpose must not contain NUL")
	}
	return []byte(purpose + "\x00" + binding)
}
