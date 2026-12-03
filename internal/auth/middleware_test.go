package auth

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

const (
	testIssuer   = "https://example.us.auth0.com/"
	testAudience = "https://gojudge-api"
)

type fakeProvisioner struct {
	calls      int
	lastClaims IdentityClaims
	user       User
	err        error
}

func (f *fakeProvisioner) Provision(_ context.Context, claims IdentityClaims) (User, error) {
	f.calls++
	f.lastClaims = claims
	if f.err != nil {
		return User{}, f.err
	}
	return f.user, nil
}

type authTestRig struct {
	privKey *rsa.PrivateKey
	cfg     Config
}

func newAuthTestRig(t *testing.T) *authTestRig {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test RSA key: %v", err)
	}

	return &authTestRig{
		privKey: privKey,
		cfg:     DefaultConfig(testIssuer, testAudience),
	}
}

func (r *authTestRig) newValidator(t *testing.T, keyFunc KeyFunc) *Validator {
	t.Helper()

	if keyFunc == nil {
		pub := &r.privKey.PublicKey
		keyFunc = func(context.Context) (any, error) { return pub, nil }
	}
	v, err := NewValidator(r.cfg, keyFunc)
	if err != nil {
		t.Fatalf("NewValidator: %v", err)
	}
	return v
}

func (r *authTestRig) signRS256(t *testing.T, key *rsa.PrivateKey, header, claims map[string]any) string {
	t.Helper()

	if key == nil {
		key = r.privKey
	}
	if header == nil {
		header = map[string]any{"alg": "RS256", "typ": "JWT"}
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(claimsJSON)

	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func validClaimsMap(now time.Time) map[string]any {
	return map[string]any{
		"sub":   "auth0|user-123",
		"iss":   testIssuer,
		"aud":   []string{testAudience},
		"iat":   now.Add(-1 * time.Minute).Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
		"email": "learner@example.com",
		"name":  "  Jane Learner  ",
	}
}

func TestNewValidator_Errors(t *testing.T) {
	pub := &newAuthTestRig(t).privKey.PublicKey
	keyFunc := func(context.Context) (any, error) { return pub, nil }

	t.Run("invalid config", func(t *testing.T) {
		if _, err := NewValidator(Config{}, keyFunc); err == nil {
			t.Fatal("expected error for invalid config, got nil")
		}
	})

	t.Run("nil keyFunc", func(t *testing.T) {
		cfg := DefaultConfig(testIssuer, testAudience)
		if _, err := NewValidator(cfg, nil); err == nil {
			t.Fatal("expected error for nil keyFunc, got nil")
		}
	})
}

func TestMiddleware_ValidToken(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, nil)

	wantUser := User{
		ID:          "6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c",
		Email:       strPtr("learner@example.com"),
		DisplayName: strPtr("Jane Learner"),
		Role:        RoleLearner,
	}
	prov := &fakeProvisioner{user: wantUser}

	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)

	var gotUser User
	var hasUser bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, hasUser = UserFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	handler := observability.RequestID(Middleware(v, prov, logger)(next))

	token := rig.signRS256(t, nil, nil, validClaimsMap(time.Now()))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !hasUser {
		t.Fatal("expected User in downstream request context")
	}
	if gotUser.ID != wantUser.ID || gotUser.Role != wantUser.Role {
		t.Fatalf("context user = %+v, want %+v", gotUser, wantUser)
	}
	if prov.calls != 1 {
		t.Fatalf("provisioner calls = %d, want 1", prov.calls)
	}
	if prov.lastClaims.Subject != "auth0|user-123" {
		t.Fatalf("claims.Subject = %q, want %q", prov.lastClaims.Subject, "auth0|user-123")
	}
	assertStringPtr(t, prov.lastClaims.Email, strPtr("learner@example.com"))
	assertStringPtr(t, prov.lastClaims.DisplayName, strPtr("Jane Learner"))
	assertNoSecretsInLogs(t, logBuf.String(), token, "learner@example.com", "auth0|user-123")
}

func TestMiddleware_IgnoresTokenRoleClaims(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, nil)

	prov := &fakeProvisioner{
		user: User{
			ID:   "user-learner",
			Role: RoleLearner,
		},
	}

	var gotRole Role
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r.Context())
		if !ok {
			t.Fatal("expected user in context")
		}
		gotRole = u.Role
		w.WriteHeader(http.StatusOK)
	})

	claims := validClaimsMap(time.Now())
	claims["https://gojudge-api/roles"] = []string{"administrator", "Adminisrator"}
	claims["role"] = "administrator"

	token := rig.signRS256(t, nil, nil, claims)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me?role=administrator", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	Middleware(v, prov, nil)(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if gotRole != RoleLearner {
		t.Fatalf("role = %q, want %q (JWT role claims must be ignored)", gotRole, RoleLearner)
	}
}

func TestMiddleware_UnauthorizedCases(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, nil)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate second RSA key: %v", err)
	}

	now := time.Now()
	validToken := rig.signRS256(t, nil, nil, validClaimsMap(now))
	tamperedToken := validToken[:len(validToken)-6] + "TAMPER"

	expiredClaims := validClaimsMap(now)
	expiredClaims["exp"] = now.Add(-10 * time.Minute).Unix()

	wrongIssClaims := validClaimsMap(now)
	wrongIssClaims["iss"] = "https://wrong-issuer.example.com/"

	wrongAudClaims := validClaimsMap(now)
	wrongAudClaims["aud"] = []string{"https://wrong-audience"}

	missingSubClaims := validClaimsMap(now)
	delete(missingSubClaims, "sub")

	overlongSubClaims := validClaimsMap(now)
	overlongSubClaims["sub"] = strings.Repeat("a", MaxSubjectLen+1)

	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	nonePayload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"auth0|1","iss":"` + testIssuer + `","aud":["` + testAudience + `"]}`))
	algNoneToken := noneHeader + "." + nonePayload + "."

	tests := []struct {
		name       string
		authHeader string
		rawSecret  string
		wantReason string
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantReason: ReasonMissingToken,
		},
		{
			name:       "non-bearer scheme",
			authHeader: "Basic dXNlcjpwYXNz",
			rawSecret:  "dXNlcjpwYXNz",
			wantReason: ReasonInvalidScheme,
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer   ",
			wantReason: ReasonInvalidScheme,
		},
		{
			name:       "bearer token with whitespace",
			authHeader: "Bearer token part2",
			rawSecret:  "token part2",
			wantReason: ReasonInvalidScheme,
		},
		{
			name:       "malformed token",
			authHeader: "Bearer not-a-jwt",
			rawSecret:  "not-a-jwt",
			wantReason: ReasonInvalidToken,
		},
		{
			name:       "tampered signature",
			authHeader: "Bearer " + tamperedToken,
			rawSecret:  tamperedToken,
			wantReason: ReasonInvalidSignature,
		},
		{
			name:       "signed with wrong key",
			authHeader: "Bearer " + rig.signRS256(t, otherKey, nil, validClaimsMap(now)),
			wantReason: ReasonInvalidSignature,
		},
		{
			name:       "expired token",
			authHeader: "Bearer " + rig.signRS256(t, nil, nil, expiredClaims),
			wantReason: ReasonTokenExpired,
		},
		{
			name:       "wrong issuer",
			authHeader: "Bearer " + rig.signRS256(t, nil, nil, wrongIssClaims),
			wantReason: ReasonInvalidIssuer,
		},
		{
			name:       "wrong audience",
			authHeader: "Bearer " + rig.signRS256(t, nil, nil, wrongAudClaims),
			wantReason: ReasonInvalidAudience,
		},
		{
			name:       "missing subject",
			authHeader: "Bearer " + rig.signRS256(t, nil, nil, missingSubClaims),
			wantReason: ReasonMissingSubject,
		},
		{
			name:       "subject exceeds max length",
			authHeader: "Bearer " + rig.signRS256(t, nil, nil, overlongSubClaims),
			wantReason: ReasonMissingSubject,
		},
		{
			name:       "alg none rejected",
			authHeader: "Bearer " + algNoneToken,
			rawSecret:  algNoneToken,
			wantReason: ReasonInvalidToken,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prov := &fakeProvisioner{user: User{ID: "should-not-be-used", Role: RoleLearner}}
			var logBuf bytes.Buffer
			logger := observability.NewLogger(&logBuf, slog.LevelDebug)

			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			handler := observability.RequestID(Middleware(v, prov, logger)(next))

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
			}
			if nextCalled {
				t.Fatal("next handler must not be called on 401")
			}
			if prov.calls != 0 {
				t.Fatalf("provisioner calls = %d, want 0 on 401", prov.calls)
			}

			var env errorEnvelope
			if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error.Code != ErrorCodeUnauthorized {
				t.Fatalf("error.code = %q, want %q", env.Error.Code, ErrorCodeUnauthorized)
			}
			if env.Error.Message != "Authentication required." {
				t.Fatalf("error.message = %q, want generic message", env.Error.Message)
			}

			logEntry := decodeSingleLogLine(t, logBuf.String())
			if got := logEntry["reason_code"]; got != tc.wantReason {
				t.Fatalf("log reason_code = %v, want %q", got, tc.wantReason)
			}
			reqID := rec.Header().Get(observability.RequestIDHeader)
			if got := logEntry["request_id"]; got != reqID || reqID == "" {
				t.Fatalf("log request_id = %v, want %q", got, reqID)
			}

			rawToken := strings.TrimPrefix(tc.authHeader, "Bearer ")
			assertNoSecretsInLogs(t, logBuf.String(), tc.rawSecret, rawToken, "Bearer ", "learner@example.com", "auth0|user-123")
		})
	}
}

func TestMiddleware_JWKSUnavailable(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, func(context.Context) (any, error) {
		return nil, ErrJWKSUnavailable
	})
	prov := &fakeProvisioner{}

	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := observability.RequestID(Middleware(v, prov, logger)(next))

	token := rig.signRS256(t, nil, nil, validClaimsMap(time.Now()))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if nextCalled || prov.calls != 0 {
		t.Fatalf("nextCalled=%v prov.calls=%d, want false and 0", nextCalled, prov.calls)
	}

	var env errorEnvelope
	if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if env.Error.Code != ErrorCodeServiceUnavailable {
		t.Fatalf("error.code = %q, want %q", env.Error.Code, ErrorCodeServiceUnavailable)
	}

	logEntry := decodeSingleLogLine(t, logBuf.String())
	if got := logEntry["reason_code"]; got != ReasonJWKSUnavailable {
		t.Fatalf("log reason_code = %v, want %q", got, ReasonJWKSUnavailable)
	}
	assertNoSecretsInLogs(t, logBuf.String(), token, "Bearer ", "learner@example.com", "auth0|user-123")
}

func TestMiddleware_ProvisioningUnavailable(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, nil)
	prov := &fakeProvisioner{err: errors.New("connection refused")}

	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := observability.RequestID(Middleware(v, prov, logger)(next))

	token := rig.signRS256(t, nil, nil, validClaimsMap(time.Now()))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if nextCalled {
		t.Fatal("next handler must not be called when provisioning fails")
	}
	if prov.calls != 1 {
		t.Fatalf("provisioner calls = %d, want 1", prov.calls)
	}

	var env errorEnvelope
	if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if env.Error.Code != ErrorCodeServiceUnavailable {
		t.Fatalf("error.code = %q, want %q", env.Error.Code, ErrorCodeServiceUnavailable)
	}

	logEntry := decodeSingleLogLine(t, logBuf.String())
	if got := logEntry["reason_code"]; got != ReasonProvisioningUnavailable {
		t.Fatalf("log reason_code = %v, want %q", got, ReasonProvisioningUnavailable)
	}
	assertNoSecretsInLogs(t, logBuf.String(), token, "Bearer ", "learner@example.com", "auth0|user-123", "connection refused")
}

func TestMiddleware_NilLoggerDoesNotPanic(t *testing.T) {
	rig := newAuthTestRig(t)
	v := rig.newValidator(t, nil)
	prov := &fakeProvisioner{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rec := httptest.NewRecorder()

	Middleware(v, prov, nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func decodeSingleLogLine(t *testing.T, raw string) map[string]any {
	t.Helper()

	line := strings.TrimSpace(raw)
	if line == "" {
		t.Fatal("expected structured log line, got empty output")
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("unmarshal log line %q: %v", line, err)
	}
	return entry
}

func assertNoSecretsInLogs(t *testing.T, logs string, forbidden ...string) {
	t.Helper()

	for _, secret := range forbidden {
		if secret != "" && strings.Contains(logs, secret) {
			t.Fatalf("sensitive value %q leaked into logs: %s", secret, logs)
		}
	}
}
