package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/observability"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type jwksKeyEntry struct {
	kid string
	key *rsa.PrivateKey
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type fakeOIDCServer struct {
	baseURL     string
	client      *http.Client
	mu          sync.RWMutex
	keys        []jwksKeyEntry
	failJWKS    bool
	jwksDelay   time.Duration
	jwksHits    atomic.Int32
	discHits    atomic.Int32
	remaining50 atomic.Int32
}

func newFakeOIDCServer(t *testing.T, initial ...jwksKeyEntry) *fakeOIDCServer {
	t.Helper()

	f := &fakeOIDCServer{
		baseURL: "https://issuer.test.local",
		keys:    initial,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		f.discHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":   f.baseURL + "/",
			"jwks_uri": f.baseURL + "/.well-known/jwks.json",
		})
	})

	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		f.jwksHits.Add(1)

		f.mu.RLock()
		failAll := f.failJWKS
		keys := append([]jwksKeyEntry(nil), f.keys...)
		f.mu.RUnlock()

		if failAll {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if f.remaining50.Add(-1) >= 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		jwkList := make([]map[string]any, 0, len(keys))
		for _, entry := range keys {
			jwkList = append(jwkList, rsaPublicJWK(entry.kid, &entry.key.PublicKey))
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": jwkList})
	})

	f.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/.well-known/jwks.json" {
				f.mu.RLock()
				delay := f.jwksDelay
				f.mu.RUnlock()
				if delay > 0 {
					timer := time.NewTimer(delay)
					select {
					case <-timer.C:
					case <-req.Context().Done():
						timer.Stop()
						return nil, req.Context().Err()
					}
				}
			}

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			resp := rec.Result()
			resp.Request = req
			return resp, nil
		}),
	}

	return f
}

func (f *fakeOIDCServer) issuer() string {
	return f.baseURL + "/"
}

func (f *fakeOIDCServer) httpClient() *http.Client {
	return f.client
}

func (f *fakeOIDCServer) setKeys(keys ...jwksKeyEntry) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys = keys
}

func (f *fakeOIDCServer) setFailJWKS(fail bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failJWKS = fail
}

func (f *fakeOIDCServer) setTransientFailures(n int32) {
	f.remaining50.Store(n)
}

func (f *fakeOIDCServer) setDelay(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jwksDelay = d
}

func rsaPublicJWK(kid string, pub *rsa.PublicKey) map[string]any {
	eBytes := big.NewInt(int64(pub.E)).Bytes()
	return map[string]any{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": kid,
		"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(eBytes),
	}
}

func generateTestKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return key
}

func signTokenWithKID(t *testing.T, key *rsa.PrivateKey, kid, issuer string, now time.Time) string {
	t.Helper()
	rig := &authTestRig{privKey: key}
	header := map[string]any{
		"alg": "RS256",
		"typ": "JWT",
		"kid": kid,
	}
	claims := map[string]any{
		"sub":   "auth0|jwks-user",
		"iss":   issuer,
		"aud":   []string{testAudience},
		"iat":   now.Add(-1 * time.Minute).Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
		"email": "learner@example.com",
		"name":  "JWKS Tester",
	}
	return rig.signRS256(t, key, header, claims)
}

func TestNewJWKSProviderAndValidator_Errors(t *testing.T) {
	t.Run("invalid config in NewJWKSProvider", func(t *testing.T) {
		if _, err := NewJWKSProvider(Config{}); err == nil {
			t.Fatal("expected error for invalid config, got nil")
		}
	})

	t.Run("nil provider in NewJWKSValidator", func(t *testing.T) {
		cfg := DefaultConfig(testIssuer, testAudience)
		if _, err := NewJWKSValidator(cfg, nil); err == nil {
			t.Fatal("expected error for nil provider, got nil")
		}
	})
}

func TestJWKSProvider_CachesWithinTTLAndRefreshesAfterExpiry(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSClock(clock.Now),
		WithJWKSRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	token := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())

	for i := 0; i < 5; i++ {
		if _, err := v.ValidateToken(context.Background(), token); err != nil {
			t.Fatalf("call %d failed: %v", i, err)
		}
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("jwks hits within TTL = %d, want 1", hits)
	}

	clock.Advance(cfg.JWKSCacheTTL + time.Second)
	if _, err := v.ValidateToken(context.Background(), token); err != nil {
		t.Fatalf("call after TTL expiry failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits after TTL expiry = %d, want 2", hits)
	}
}

func TestJWKSProvider_StaleCacheGraceAndOutage503(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 1
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSClock(clock.Now),
		WithJWKSRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	prov := &fakeProvisioner{user: User{ID: "u-1", Role: RoleLearner}}
	var logBuf bytes.Buffer
	logger := observability.NewLogger(&logBuf, slog.LevelDebug)
	handler := observability.RequestID(Middleware(v, prov, logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	token := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())

	doReq := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Warm cache while provider is healthy.
	if rec := doReq(); rec.Code != http.StatusOK {
		t.Fatalf("warm cache status = %d, want 200", rec.Code)
	}

	// Simulate provider outage and move past 5-minute TTL, still inside 24-hour grace.
	oidc.setFailJWKS(true)
	clock.Advance(10 * time.Minute)
	if rec := doReq(); rec.Code != http.StatusOK {
		t.Fatalf("stale cache at +10m status = %d, want 200", rec.Code)
	}

	// Still inside 24-hour grace window.
	clock.Advance(23*time.Hour + 49*time.Minute)
	if rec := doReq(); rec.Code != http.StatusOK {
		t.Fatalf("stale cache at +23h59m status = %d, want 200", rec.Code)
	}

	// Past 24-hour grace window -> must fail with 503.
	logBuf.Reset()
	callsBefore := prov.calls
	clock.Advance(2 * time.Minute)
	rec := doReq()
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expired stale cache at +24h01m status = %d, want 503; body = %s", rec.Code, rec.Body.String())
	}
	if prov.calls != callsBefore {
		t.Fatalf("provisioner must not be called when JWKS is unavailable")
	}

	entry := decodeSingleLogLine(t, logBuf.String())
	if got := entry["reason_code"]; got != ReasonJWKSUnavailable {
		t.Fatalf("reason_code = %v, want %q", got, ReasonJWKSUnavailable)
	}
	assertNoSecretsInLogs(t, logBuf.String(), token, "Bearer ")
}

func TestJWKSProvider_EmptyCacheOutageReturns503(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	oidc.setFailJWKS(true)

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 2
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	token := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	_, err = v.ValidateToken(context.Background(), token)
	if !errors.Is(err, ErrJWKSUnavailable) {
		t.Fatalf("err = %v, want ErrJWKSUnavailable", err)
	}
	// 1 initial attempt + 2 retries = 3 JWKS hits.
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits = %d, want 3 (1 + 2 retries)", hits)
	}
}

func TestJWKSProvider_RetriesTransientFailures(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	oidc.setTransientFailures(2)

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 3
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSRetryDelay(time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	token := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), token); err != nil {
		t.Fatalf("expected transient failure recovery, got: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits = %d, want 3 (2 failures + 1 success)", hits)
	}
}

func TestJWKSProvider_FetchTimeout(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	oidc.setDelay(200 * time.Millisecond)

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSFetchTimeout = 30 * time.Millisecond
	cfg.JWKSMaxRetries = 1

	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	_, err = provider.KeyFunc(context.Background())
	if !errors.Is(err, ErrJWKSUnavailable) {
		t.Fatalf("err = %v, want ErrJWKSUnavailable on slow JWKS endpoint", err)
	}
}

func TestJWKSProvider_UnknownKidRotationAndCooldown(t *testing.T) {
	key1 := generateTestKey(t)
	key2 := generateTestKey(t)
	bogusKey := generateTestKey(t)

	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSClock(clock.Now),
		WithJWKSRetryDelay(0),
		WithJWKSRefreshCooldown(10*time.Second),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	// Warm cache with key-1.
	tok1 := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok1); err != nil {
		t.Fatalf("key-1 validation failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("initial jwks hits = %d, want 1", hits)
	}

	// Rotate server keys to include key-2 while cache is still fresh.
	oidc.setKeys(
		jwksKeyEntry{kid: "key-1", key: key1},
		jwksKeyEntry{kid: "key-2", key: key2},
	)
	tok2 := signTokenWithKID(t, key2, "key-2", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok2); err != nil {
		t.Fatalf("key-2 validation after rotation failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits after key-2 rotation = %d, want 2", hits)
	}

	// Advance past cooldown and send an unknown kid -> triggers 1 refresh, still fails with 401-class error.
	clock.Advance(15 * time.Second)
	bogusTok := signTokenWithKID(t, bogusKey, "key-bogus", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), bogusTok); err == nil || errors.Is(err, ErrJWKSUnavailable) {
		t.Fatalf("bogus kid err = %v, want non-nil validation error (not ErrJWKSUnavailable)", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits after unknown kid = %d, want 3", hits)
	}

	// Immediate second unknown kid within cooldown -> must NOT hit JWKS server again.
	if _, err := v.ValidateToken(context.Background(), bogusTok); err == nil {
		t.Fatal("expected error for bogus kid on repeat call")
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits within cooldown = %d, want 3 (bounded refresh)", hits)
	}
}

func TestJWKSProvider_ConcurrentAccess(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	provider, err := NewJWKSProvider(cfg,
		WithJWKSHTTPClient(oidc.httpClient()),
		WithJWKSClock(clock.Now),
		WithJWKSRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	token := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())

	runBatch := func() {
		var wg sync.WaitGroup
		errs := make(chan error, 20)
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := v.ValidateToken(context.Background(), token); err != nil {
					errs <- err
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatalf("concurrent ValidateToken failed: %v", err)
		}
	}

	runBatch()
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("jwks hits after concurrent cold-start batch = %d, want 1", hits)
	}

	clock.Advance(cfg.JWKSCacheTTL + time.Second)
	runBatch()
	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits after concurrent post-TTL batch = %d, want 2", hits)
	}
}
