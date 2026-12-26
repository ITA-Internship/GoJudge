package auth0

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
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
	baseURL      string
	client       *http.Client
	mu           sync.RWMutex
	keys         []jwksKeyEntry
	failJWKS     bool
	jwksGate     func(context.Context) error
	jwksPostGate func(context.Context) error
	jwksHits     atomic.Int32
	discHits     atomic.Int32
	remaining50  atomic.Int32
}

func newFakeOIDCServer(t *testing.T, initial ...jwksKeyEntry) *fakeOIDCServer {
	t.Helper()

	f := &fakeOIDCServer{
		baseURL: "https://issuer.test.local",
		keys:    initial,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		f.discHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.MarshalWrite(w, map[string]string{
			"issuer":   f.baseURL + "/",
			"jwks_uri": f.baseURL + "/.well-known/jwks.json",
		})
	})

	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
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
		_ = json.MarshalWrite(w, map[string]any{"keys": jwkList})
	})

	f.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/.well-known/jwks.json" {
				f.mu.RLock()
				gate := f.jwksGate
				f.mu.RUnlock()
				if gate != nil {
					if err := gate(req.Context()); err != nil {
						return nil, err
					}
				}
			}

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if req.URL.Path == "/.well-known/jwks.json" {
				f.mu.RLock()
				postGate := f.jwksPostGate
				f.mu.RUnlock()
				if postGate != nil {
					if err := postGate(req.Context()); err != nil {
						return nil, err
					}
				}
			}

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

func (f *fakeOIDCServer) setJWKSGate(gate func(context.Context) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jwksGate = gate
}

func (f *fakeOIDCServer) setJWKSPostGate(gate func(context.Context) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jwksPostGate = gate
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
	return signRS256(t, key, header, claims)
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
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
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

func TestJWKSProvider_StaleCacheGraceAndOutage(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 1
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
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
		t.Fatalf("warm cache validation failed: %v", err)
	}

	oidc.setFailJWKS(true)
	clock.Advance(10 * time.Minute)
	if _, err := v.ValidateToken(context.Background(), token); err != nil {
		t.Fatalf("stale cache at +10m failed: %v", err)
	}

	clock.Advance(23*time.Hour + 49*time.Minute)
	if _, err := v.ValidateToken(context.Background(), token); err != nil {
		t.Fatalf("stale cache at +23h59m failed: %v", err)
	}

	clock.Advance(2 * time.Minute)
	_, err = v.ValidateToken(context.Background(), token)
	if !errors.Is(err, auth.ErrJWKSUnavailable) {
		t.Fatalf("expired stale cache at +24h01m err = %v, want ErrJWKSUnavailable", err)
	}
}

func TestJWKSProvider_EmptyCacheOutageReturnsUnavailable(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	oidc.setFailJWKS(true)

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 2
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithRetryDelay(0),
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
	if !errors.Is(err, auth.ErrJWKSUnavailable) {
		t.Fatalf("err = %v, want ErrJWKSUnavailable", err)
	}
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
		WithHTTPClient(oidc.httpClient()),
		WithRetryDelay(time.Millisecond),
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
	oidc.setJWKSGate(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSFetchTimeout = 30 * time.Millisecond
	cfg.JWKSMaxRetries = 1

	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	_, err = provider.KeyFunc(context.Background())
	if !errors.Is(err, auth.ErrJWKSUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want ErrJWKSUnavailable wrapping context.DeadlineExceeded", err)
	}
}

func TestJWKSProvider_SharedFetchTimeoutHonoursRetries(t *testing.T) {
	t.Run("derived deadline covers configured attempts and worst-case backoff", func(t *testing.T) {
		cfg := DefaultConfig(testIssuer, testAudience)
		provider, err := NewJWKSProvider(cfg)
		if err != nil {
			t.Fatalf("NewJWKSProvider: %v", err)
		}

		// Default: 4 attempts x 5s + max jittered backoff (150ms + 225ms + 337.5ms) + slack.
		minExpected := time.Duration(cfg.JWKSMaxRetries+1)*cfg.JWKSFetchTimeout + 712*time.Millisecond
		got := provider.sharedFetchTimeout()
		if got < minExpected {
			t.Fatalf("sharedFetchTimeout() = %v, want >= %v", got, minExpected)
		}
	})

	t.Run("all configured retry attempts execute when each attempt times out", func(t *testing.T) {
		key1 := generateTestKey(t)
		oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
		var attempts atomic.Int32
		oidc.setJWKSGate(func(ctx context.Context) error {
			attempts.Add(1)
			<-ctx.Done()
			return ctx.Err()
		})

		cfg := DefaultConfig(oidc.issuer(), testAudience)
		cfg.JWKSFetchTimeout = 25 * time.Millisecond
		cfg.JWKSMaxRetries = 3

		provider, err := NewJWKSProvider(cfg,
			WithHTTPClient(oidc.httpClient()),
			WithRetryDelay(5*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewJWKSProvider: %v", err)
		}

		_, err = provider.KeyFunc(context.Background())
		if !errors.Is(err, auth.ErrJWKSUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v, want ErrJWKSUnavailable wrapping context.DeadlineExceeded", err)
		}
		if got := attempts.Load(); got != 4 {
			t.Fatalf("timeout attempts = %d, want 4 (1 initial + 3 retries)", got)
		}
	})
}

func TestJWKSProvider_BadSignatureForKnownKidDoesNotRefresh(t *testing.T) {
	key1 := generateTestKey(t)
	wrongKey := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	validTok := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), validTok); err != nil {
		t.Fatalf("initial validation failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("initial jwks hits = %d, want 1", hits)
	}

	// Token claims a known kid ("key-1") but is signed with a different key.
	forgedTok := signTokenWithKID(t, wrongKey, "key-1", oidc.issuer(), time.Now())
	_, err = v.ValidateToken(context.Background(), forgedTok)
	if !errors.Is(err, auth.ErrInvalidSignature) {
		t.Fatalf("forged token err = %v, want ErrInvalidSignature", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("jwks hits after bad signature on known kid = %d, want 1 (no refresh)", hits)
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
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
		WithRefreshCooldown(10*time.Second),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	tok1 := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok1); err != nil {
		t.Fatalf("key-1 validation failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("initial jwks hits = %d, want 1", hits)
	}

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

	clock.Advance(15 * time.Second)
	bogusTok := signTokenWithKID(t, bogusKey, "key-bogus", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), bogusTok); err == nil || errors.Is(err, auth.ErrJWKSUnavailable) {
		t.Fatalf("bogus kid err = %v, want non-nil validation error (not ErrJWKSUnavailable)", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits after unknown kid = %d, want 3", hits)
	}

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
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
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

func TestJWKSProvider_RefreshDoesNotBlockFreshCacheReads(t *testing.T) {
	key1 := generateTestKey(t)
	key2 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	tok1 := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok1); err != nil {
		t.Fatalf("warm cache validation failed: %v", err)
	}

	oidc.setKeys(
		jwksKeyEntry{kid: "key-1", key: key1},
		jwksKeyEntry{kid: "key-2", key: key2},
	)

	refreshStarted := make(chan struct{})
	releaseRefresh := make(chan struct{})
	var startOnce sync.Once
	oidc.setJWKSGate(func(ctx context.Context) error {
		startOnce.Do(func() { close(refreshStarted) })
		select {
		case <-releaseRefresh:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	type refreshResult struct {
		refreshed bool
		err       error
	}
	refreshDone := make(chan refreshResult, 1)
	go func() {
		refreshed, err := provider.Refresh(context.Background())
		refreshDone <- refreshResult{refreshed: refreshed, err: err}
	}()

	select {
	case <-refreshStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Refresh fetch to start")
	}

	readDone := make(chan error, 1)
	go func() {
		_, err := v.ValidateToken(context.Background(), tok1)
		readDone <- err
	}()

	select {
	case err := <-readDone:
		if err != nil {
			t.Fatalf("fresh cache read during slow Refresh failed: %v", err)
		}
	case <-time.After(time.Second):
		close(releaseRefresh)
		t.Fatal("fresh cache read blocked while Refresh was in flight")
	}

	close(releaseRefresh)
	res := <-refreshDone
	if res.err != nil || !res.refreshed {
		t.Fatalf("Refresh() = (%v, %v), want (true, nil)", res.refreshed, res.err)
	}
	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits = %d, want 2", hits)
	}

	oidc.setJWKSGate(nil)
	tok2 := signTokenWithKID(t, key2, "key-2", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok2); err != nil {
		t.Fatalf("validation with refreshed key-2 failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits after key-2 validation = %d, want 2", hits)
	}
}

func TestJWKSProvider_ConcurrentRefreshDeduplicatesFetches(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
		WithRefreshCooldown(10*time.Second),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	if _, err := provider.KeyFunc(context.Background()); err != nil {
		t.Fatalf("warm cache KeyFunc failed: %v", err)
	}

	fetchStarted := make(chan struct{})
	releaseFetch := make(chan struct{})
	var startOnce sync.Once
	oidc.setJWKSGate(func(ctx context.Context) error {
		startOnce.Do(func() { close(fetchStarted) })
		select {
		case <-releaseFetch:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	const callers = 10
	start := make(chan struct{})
	type refreshOutcome struct {
		refreshed bool
		err       error
	}
	outcomes := make(chan refreshOutcome, callers)

	for i := 0; i < callers; i++ {
		go func() {
			<-start
			refreshed, err := provider.Refresh(context.Background())
			outcomes <- refreshOutcome{refreshed: refreshed, err: err}
		}()
	}

	close(start)

	select {
	case <-fetchStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Refresh fetch to start")
	}

	// All remaining callers within cooldown must return immediately without blocking on the in-flight fetch.
	skipped := 0
	for i := 0; i < callers-1; i++ {
		select {
		case out := <-outcomes:
			if out.err != nil {
				close(releaseFetch)
				t.Fatalf("concurrent Refresh returned error: %v", out.err)
			}
			if out.refreshed {
				close(releaseFetch)
				t.Fatal("expected cooldown caller to return refreshed=false before in-flight fetch finished")
			}
			skipped++
		case <-time.After(time.Second):
			close(releaseFetch)
			t.Fatalf("cooldown callers blocked while Refresh fetch was in flight (got %d/%d)", skipped, callers-1)
		}
	}

	close(releaseFetch)

	select {
	case out := <-outcomes:
		if out.err != nil || !out.refreshed {
			t.Fatalf("leading Refresh() = (%v, %v), want (true, nil)", out.refreshed, out.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for leading Refresh to complete")
	}

	if hits := oidc.jwksHits.Load(); hits != 2 {
		t.Fatalf("jwks hits = %d, want 2 (1 warm + 1 refresh)", hits)
	}
}

func TestJWKSProvider_ConcurrentExpiredCacheFetchFailure(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 1
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	if _, err := provider.KeyFunc(context.Background()); err != nil {
		t.Fatalf("warm cache KeyFunc failed: %v", err)
	}

	runConcurrentExpiredFetch := func(t *testing.T) []error {
		t.Helper()

		fetchStarted := make(chan struct{})
		releaseFetch := make(chan struct{})
		var startOnce sync.Once
		oidc.setJWKSGate(func(ctx context.Context) error {
			startOnce.Do(func() { close(fetchStarted) })
			select {
			case <-releaseFetch:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})

		const callers = 8
		errs := make([]error, callers)
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[0] = provider.KeyFunc(context.Background())
		}()

		select {
		case <-fetchStarted:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for leading expired-cache fetch")
		}

		followersReady := make(chan struct{}, callers-1)
		for i := 1; i < callers; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				followersReady <- struct{}{}
				_, errs[idx] = provider.KeyFunc(context.Background())
			}(i)
		}
		for i := 0; i < callers-1; i++ {
			<-followersReady
		}
		// Allow followers to enter singleflight before releasing the failing upstream call.
		time.Sleep(25 * time.Millisecond)

		close(releaseFetch)
		wg.Wait()
		oidc.setJWKSGate(nil)
		return errs
	}

	oidc.setFailJWKS(true)

	// Within the 24h stale grace window, all concurrent callers fall back to stale keys using one shared fetch.
	clock.Advance(cfg.JWKSCacheTTL + time.Minute)
	hitsBefore := oidc.jwksHits.Load()
	errs := runConcurrentExpiredFetch(t)
	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d within stale grace returned err = %v, want nil", i, err)
		}
	}
	if delta := oidc.jwksHits.Load() - hitsBefore; delta != 2 {
		t.Fatalf("jwks hits during concurrent stale fallback = %d, want 2 (1 attempt + 1 retry)", delta)
	}

	// Past the 24h stale grace window, all concurrent callers receive ErrJWKSUnavailable from one shared fetch.
	clock.Advance(cfg.JWKSStaleGrace + time.Minute)
	hitsBefore = oidc.jwksHits.Load()
	errs = runConcurrentExpiredFetch(t)
	for i, err := range errs {
		if !errors.Is(err, auth.ErrJWKSUnavailable) {
			t.Fatalf("caller %d past stale grace err = %v, want ErrJWKSUnavailable", i, err)
		}
	}
	if delta := oidc.jwksHits.Load() - hitsBefore; delta != 2 {
		t.Fatalf("jwks hits during concurrent outage past grace = %d, want 2 (1 attempt + 1 retry)", delta)
	}
}

func TestJWKSProvider_CancelledWaiterDoesNotCancelSharedFetch(t *testing.T) {
	key1 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithRetryDelay(0),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	fetchStarted := make(chan struct{})
	releaseFetch := make(chan struct{})
	var upstreamCancelled atomic.Bool
	var startOnce sync.Once
	oidc.setJWKSGate(func(ctx context.Context) error {
		startOnce.Do(func() { close(fetchStarted) })
		select {
		case <-releaseFetch:
			return nil
		case <-ctx.Done():
			upstreamCancelled.Store(true)
			return ctx.Err()
		}
	})

	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()

	errACh := make(chan error, 1)
	go func() {
		_, err := provider.KeyFunc(ctxA)
		errACh <- err
	}()

	select {
	case <-fetchStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for shared fetch to start")
	}

	waiterReady := make(chan struct{})
	errBCh := make(chan error, 1)
	go func() {
		close(waiterReady)
		_, err := provider.KeyFunc(context.Background())
		errBCh <- err
	}()
	<-waiterReady
	// Give the second waiter time to attach to the in-flight singleflight group.
	time.Sleep(25 * time.Millisecond)

	cancelA()

	select {
	case errA := <-errACh:
		if !errors.Is(errA, auth.ErrJWKSUnavailable) || !errors.Is(errA, context.Canceled) {
			close(releaseFetch)
			t.Fatalf("cancelled caller err = %v, want ErrJWKSUnavailable wrapping context.Canceled", errA)
		}
	case <-time.After(time.Second):
		close(releaseFetch)
		t.Fatal("cancelled caller did not return promptly")
	}

	close(releaseFetch)

	select {
	case errB := <-errBCh:
		if errB != nil {
			t.Fatalf("second waiter err = %v, want nil", errB)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for second waiter to finish")
	}

	if upstreamCancelled.Load() {
		t.Fatal("upstream fetch context was cancelled when the initiating caller cancelled")
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("jwks hits = %d, want 1", hits)
	}

	oidc.setJWKSGate(nil)
	if _, err := provider.KeyFunc(context.Background()); err != nil {
		t.Fatalf("cached KeyFunc after shared fetch failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 1 {
		t.Fatalf("jwks hits after cache hit = %d, want 1", hits)
	}
}

func TestJWKSProvider_RefreshAndTTLExpiry(t *testing.T) {
	key1 := generateTestKey(t)
	key2 := generateTestKey(t)
	oidc := newFakeOIDCServer(t, jwksKeyEntry{kid: "key-1", key: key1})
	clock := newFakeClock(time.Now())

	cfg := DefaultConfig(oidc.issuer(), testAudience)
	cfg.JWKSMaxRetries = 0
	provider, err := NewJWKSProvider(cfg,
		WithHTTPClient(oidc.httpClient()),
		WithClock(clock.Now),
		WithRetryDelay(0),
		WithRefreshCooldown(10*time.Second),
	)
	if err != nil {
		t.Fatalf("NewJWKSProvider: %v", err)
	}

	v, err := NewJWKSValidator(cfg, provider)
	if err != nil {
		t.Fatalf("NewJWKSValidator: %v", err)
	}

	tok1 := signTokenWithKID(t, key1, "key-1", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok1); err != nil {
		t.Fatalf("initial validation failed: %v", err)
	}

	// Start a normal TTL-expired fetch while the IdP still serves pre-rotation [key-1],
	// then pause its response in transit before keys rotate.
	clock.Advance(cfg.JWKSCacheTTL + time.Minute)
	preRotationServed := make(chan struct{})
	releasePreRotation := make(chan struct{})
	var holdOnce sync.Once
	oidc.setJWKSPostGate(func(ctx context.Context) error {
		held := false
		holdOnce.Do(func() {
			held = true
			close(preRotationServed)
		})
		if !held {
			return nil
		}
		select {
		case <-releasePreRotation:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	keyFuncErrCh := make(chan error, 1)
	go func() {
		_, err := provider.KeyFunc(context.Background())
		keyFuncErrCh <- err
	}()

	select {
	case <-preRotationServed:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for pre-rotation normal fetch to read keys")
	}

	// Rotate keys on the IdP while the pre-rotation normal fetch is still in flight.
	oidc.setKeys(
		jwksKeyEntry{kid: "key-1", key: key1},
		jwksKeyEntry{kid: "key-2", key: key2},
	)

	// Forced Refresh must run on its own singleflight key and return rotated keys immediately.
	type refreshResult struct {
		refreshed bool
		err       error
	}
	refreshDone := make(chan refreshResult, 1)
	go func() {
		refreshed, err := provider.Refresh(context.Background())
		refreshDone <- refreshResult{refreshed: refreshed, err: err}
	}()

	select {
	case res := <-refreshDone:
		if res.err != nil || !res.refreshed {
			close(releasePreRotation)
			t.Fatalf("Refresh() = (%v, %v), want (true, nil)", res.refreshed, res.err)
		}
	case <-time.After(time.Second):
		close(releasePreRotation)
		t.Fatal("Refresh blocked on in-flight normal fetch instead of running independently")
	}

	// Release the slower pre-rotation fetch; it must succeed without overwriting the newer rotated cache.
	close(releasePreRotation)
	if err := <-keyFuncErrCh; err != nil {
		t.Fatalf("TTL-expired KeyFunc err = %v, want nil", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits = %d, want 3 (1 warm + 1 normal fetch + 1 independent refresh)", hits)
	}

	oidc.setJWKSPostGate(nil)
	tok2 := signTokenWithKID(t, key2, "key-2", oidc.issuer(), time.Now())
	if _, err := v.ValidateToken(context.Background(), tok2); err != nil {
		t.Fatalf("key-2 validation failed after slower pre-rotation fetch completed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits after cached key-2 validation = %d, want 3", hits)
	}

	// Cache TTL must be measured from the rotated refresh timestamp.
	clock.Advance(cfg.JWKSCacheTTL - time.Second)
	if _, err := v.ValidateToken(context.Background(), tok2); err != nil {
		t.Fatalf("validation just before refreshed TTL expiry failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 3 {
		t.Fatalf("jwks hits before refreshed TTL expiry = %d, want 3", hits)
	}

	clock.Advance(2 * time.Second)
	if _, err := v.ValidateToken(context.Background(), tok2); err != nil {
		t.Fatalf("validation after refreshed TTL expiry failed: %v", err)
	}
	if hits := oidc.jwksHits.Load(); hits != 4 {
		t.Fatalf("jwks hits after refreshed TTL expiry = %d, want 4", hits)
	}
}
