//go:build integration

package api_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	audience = "https://gojudge-api"
	keyID    = "test-key"
)

// fakeAuth0 is a local token issuer with its own key pair. The application is
// pointed at it through the issuer setting and validates tokens as usual.
type fakeAuth0 struct {
	issuer string
	key    *rsa.PrivateKey
}

// newFakeAuth0 starts a server that publishes the public key the way Auth0
// does. It is stopped when the test ends.
func newFakeAuth0(t *testing.T) *fakeAuth0 {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	f := &fakeAuth0{key: key}

	mux := http.NewServeMux()
	// Where the keys are.
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":   f.issuer,
			"jwks_uri": f.issuer + ".well-known/jwks.json",
		})
	})
	// The public keys themselves (JWKS).
	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA",
			"alg": "RS256",
			"use": "sig",
			"kid": keyID,
			"n":   b64(key.N.Bytes()),
			"e":   b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f.issuer = srv.URL + "/"
	return f
}

// token returns a signed access token (header.claims.signature) valid for an hour.
// claims adds optional fields such as email or name and may be nil; iss, aud,
// sub and exp are always set here.
func (f *fakeAuth0) token(t *testing.T, subject string, claims map[string]any) string {
	t.Helper()
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": keyID})
	if err != nil {
		t.Fatalf("encode token header: %v", err)
	}
	all := map[string]any{}
	maps.Copy(all, claims)
	all["iss"] = f.issuer
	all["aud"] = audience
	all["sub"] = subject
	all["exp"] = time.Now().Add(time.Hour).Unix()
	payload, err := json.Marshal(all)
	if err != nil {
		t.Fatalf("encode token claims: %v", err)
	}

	signed := b64(header) + "." + b64(payload)
	sum := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed + "." + b64(signature)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
