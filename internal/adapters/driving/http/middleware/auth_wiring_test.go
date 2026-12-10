package middleware_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/auth0"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

type fakeUserProvisioner struct {
	calls      int
	lastClaims user.IdentityClaims
	user       user.User
	err        error
}

func (f *fakeUserProvisioner) Provision(_ context.Context, claims user.IdentityClaims) (user.User, error) {
	f.calls++
	f.lastClaims = claims
	if f.err != nil {
		return user.User{}, f.err
	}
	return f.user, nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestAuthenticate_EndToEndHexagonalWiring(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	const (
		issuerBase = "https://issuer.test.local"
		issuer     = issuerBase + "/"
		audience   = "https://gojudge-api"
		kid        = "key-1"
	)

	var (
		mu       sync.RWMutex
		failJWKS bool
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":   issuer,
			"jwks_uri": issuerBase + "/.well-known/jwks.json",
		})
	})
	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		mu.RLock()
		fail := failJWKS
		mu.RUnlock()
		if fail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		pub := &key.PublicKey
		jwk := map[string]any{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": kid,
			"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{jwk}})
	})

	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			resp := rec.Result()
			resp.Request = req
			return resp, nil
		}),
	}

	now := time.Now()
	var clockMu sync.Mutex
	curTime := now
	clockNow := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return curTime
	}
	advanceClock := func(d time.Duration) {
		clockMu.Lock()
		defer clockMu.Unlock()
		curTime = curTime.Add(d)
	}

	cfg := auth0.DefaultConfig(issuer, audience)
	cfg.JWKSMaxRetries = 1
	provider, err := auth0.NewJWKSProvider(cfg,
		auth0.WithHTTPClient(client),
		auth0.WithClock(clockNow),
		auth0.WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	validator, err := auth0.NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	email := "learner@example.com"
	displayName := "Jane Learner"
	prov := &fakeUserProvisioner{
		user: user.User{
			ID:          "6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c",
			Email:       &email,
			DisplayName: &displayName,
			Role:        user.RoleLearner,
		},
	}

	svc, err := auth.NewService(validator, prov)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)

	var gotUser user.User
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ok bool
		gotUser, ok = auth.UserFromContext(r.Context())
		if !ok {
			t.Fatal("expected user in request context")
		}
		w.WriteHeader(http.StatusOK)
	})

	handler := observability.RequestID(middleware.Authenticate(svc, logger)(next))

	headerJSON, _ := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT", "kid": kid})
	claimsJSON, _ := json.Marshal(map[string]any{
		"sub":                       "auth0|user-123",
		"iss":                       issuer,
		"aud":                       []string{audience},
		"iat":                       now.Add(-time.Minute).Unix(),
		"exp":                       now.Add(15 * time.Minute).Unix(),
		"email":                     email,
		"name":                      "  Jane Learner  ",
		"https://gojudge-api/roles": []string{"administrator", "Adminisrator"},
		"role":                      "administrator",
	})
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(claimsJSON)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	token := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)

	doReq := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me?role=administrator", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Warm cache: valid token resolves learner from provisioner and ignores JWT role claims.
	if rec := doReq(); rec.Code != http.StatusOK {
		t.Fatalf("warm cache status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if gotUser.Role != user.RoleLearner {
		t.Fatalf("role = %q, want %q", gotUser.Role, user.RoleLearner)
	}
	if prov.lastClaims.Subject != "auth0|user-123" {
		t.Fatalf("claims.Subject = %q, want auth0|user-123", prov.lastClaims.Subject)
	}

	// Outage within 24h stale grace continues serving.
	mu.Lock()
	failJWKS = true
	mu.Unlock()
	advanceClock(10 * time.Minute)
	if rec := doReq(); rec.Code != http.StatusOK {
		t.Fatalf("stale cache at +10m status = %d, want 200", rec.Code)
	}

	// Outage past 24h stale grace returns 503 and logs reason_code without secrets.
	logBuf.Reset()
	callsBefore := prov.calls
	advanceClock(24 * time.Hour)
	rec := doReq()
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expired stale cache status = %d, want 503; body = %s", rec.Code, rec.Body.String())
	}
	if prov.calls != callsBefore {
		t.Fatal("user provisioner must not be called when JWKS is unavailable")
	}

	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if env.Error.Code != httperr.CodeServiceUnavailable {
		t.Fatalf("error.code = %q, want %q", env.Error.Code, httperr.CodeServiceUnavailable)
	}
	if !strings.Contains(logBuf.String(), middleware.ReasonJWKSUnavailable) {
		t.Fatalf("expected reason_code %q in logs, got %s", middleware.ReasonJWKSUnavailable, logBuf.String())
	}
	if strings.Contains(logBuf.String(), token) || strings.Contains(logBuf.String(), "Bearer ") {
		t.Fatalf("token leaked into logs: %s", logBuf.String())
	}
}
