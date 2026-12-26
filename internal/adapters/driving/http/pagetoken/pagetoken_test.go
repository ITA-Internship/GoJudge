package pagetoken_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/pagetoken"
)

func newCodec(t *testing.T, fill byte) *pagetoken.Codec {
	t.Helper()
	c, err := pagetoken.New(bytes.Repeat([]byte{fill}, pagetoken.KeySize))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestNew_KeySize(t *testing.T) {
	for _, n := range []int{0, 16, 31, 33, 64} {
		if _, err := pagetoken.New(make([]byte, n)); err == nil {
			t.Fatalf("New with a %d-byte key: err = nil, want an error", n)
		}
	}
}

func TestSealOpen_RoundTrip(t *testing.T) {
	c := newCodec(t, 1)
	payload := []byte("cursor \x00 with any bytes \xff")

	token := c.Seal("catalogue/v1", "two sum", payload)
	got, err := c.Open("catalogue/v1", "two sum", token)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("Open = %q, want %q", got, payload)
	}
}

// The token is URL-safe and does not show the payload in clear text.
func TestSeal_OpaqueAndURLSafe(t *testing.T) {
	c := newCodec(t, 1)
	token := c.Seal("catalogue/v1", "", []byte("Two Sum"))

	if strings.ContainsAny(token, "+/=") {
		t.Fatalf("token %q is not URL-safe base64 without padding", token)
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("token is not base64url: %v", err)
	}
	if bytes.Contains(raw, []byte("Two Sum")) {
		t.Fatal("token contains the payload in clear text")
	}
}

// SPEC-F02 FR-14: equal inputs give equal tokens, so a response that holds
// a token keeps its ETag. Any different input gives a different token.
func TestSeal_Deterministic(t *testing.T) {
	c := newCodec(t, 1)
	token := c.Seal("catalogue/v1", "sum", []byte("cursor"))

	if again := c.Seal("catalogue/v1", "sum", []byte("cursor")); again != token {
		t.Fatalf("second seal = %q, want the same token %q", again, token)
	}
	others := []string{
		c.Seal("catalogue/v1", "sum", []byte("cursor2")),
		c.Seal("catalogue/v1", "two", []byte("cursor")),
		c.Seal("submissions/v1", "sum", []byte("cursor")),
		newCodec(t, 2).Seal("catalogue/v1", "sum", []byte("cursor")),
	}
	for i, other := range others {
		if other == token {
			t.Fatalf("input %d gave the same token as another input", i)
		}
	}
}

// The binding and the payload are hashed with a length prefix: moving bytes
// from one to the other changes the nonce, so GCM never reuses a nonce for
// different plaintexts.
func TestSeal_NonceSeparatesBindingAndPayload(t *testing.T) {
	c := newCodec(t, 1)
	a, _ := base64.RawURLEncoding.DecodeString(c.Seal("p", "b", []byte("c")))
	b, _ := base64.RawURLEncoding.DecodeString(c.Seal("p", "bc", []byte("")))
	if bytes.Equal(a[:12], b[:12]) {
		t.Fatal("different (binding, payload) pairs got the same nonce")
	}
}

// SPEC-F02 FR-10: any token that this server did not issue for this purpose
// and binding is ErrInvalidToken.
func TestOpen_Rejects(t *testing.T) {
	c := newCodec(t, 1)
	token := c.Seal("catalogue/v1", "sum", []byte("payload"))
	raw, _ := base64.RawURLEncoding.DecodeString(token)

	flipped := bytes.Clone(raw)
	flipped[len(flipped)-1] ^= 0x01
	changed := base64.RawURLEncoding.EncodeToString(flipped)

	tests := []struct {
		name    string
		codec   *pagetoken.Codec
		purpose string
		binding string
		token   string
	}{
		{"empty", c, "catalogue/v1", "sum", ""},
		{"not base64", c, "catalogue/v1", "sum", "not a token!"},
		{"padded base64", c, "catalogue/v1", "sum", token + "=="},
		{"too short", c, "catalogue/v1", "sum", base64.RawURLEncoding.EncodeToString(raw[:10])},
		{"one bit changed", c, "catalogue/v1", "sum", changed},
		{"truncated", c, "catalogue/v1", "sum", token[:len(token)-2]},
		{"other binding", c, "catalogue/v1", "two", token},
		{"empty binding", c, "catalogue/v1", "", token},
		{"other purpose", c, "submissions/v1", "sum", token},
		{"other key", newCodec(t, 2), "catalogue/v1", "sum", token},
		{"too long", c, "catalogue/v1", "sum", strings.Repeat("A", pagetoken.MaxTokenLength+1)},
		{"client-built", c, "catalogue/v1", "sum", base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdefghijklmnopqrstuvwxyz"))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.codec.Open(tc.purpose, tc.binding, tc.token)
			if !errors.Is(err, pagetoken.ErrInvalidToken) {
				t.Fatalf("Open: err = %v, want ErrInvalidToken", err)
			}
			if got != nil {
				t.Fatalf("Open returned payload %q with an error", got)
			}
		})
	}
}

// The purpose and binding are joined without ambiguity.
func TestOpen_PurposeBindingBoundary(t *testing.T) {
	c := newCodec(t, 1)
	token := c.Seal("a", "bc", []byte("x"))
	if _, err := c.Open("ab", "c", token); !errors.Is(err, pagetoken.ErrInvalidToken) {
		t.Fatalf("Open with a shifted boundary: err = %v, want ErrInvalidToken", err)
	}
}

func TestSeal_PanicsOnNULInPurpose(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Seal with NUL in the purpose did not panic")
		}
	}()
	newCodec(t, 1).Seal("bad\x00purpose", "", nil)
}
