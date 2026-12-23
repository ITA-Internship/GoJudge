package auth0

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/auth0/go-jwt-middleware/v3/jwks"
	"golang.org/x/sync/singleflight"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
)

const (
	defaultJWKSRetryDelay      = 100 * time.Millisecond
	defaultJWKSRefreshCooldown = 10 * time.Second
)

// JWKSOption customizes optional JWKSProvider behavior.
type JWKSOption func(*JWKSProvider)

// WithHTTPClient overrides the HTTP client used to fetch OIDC metadata and JWKS.
func WithHTTPClient(client *http.Client) JWKSOption {
	return func(p *JWKSProvider) {
		if client != nil {
			p.httpClient = client
		}
	}
}

// WithClock overrides the clock used to evaluate cache TTL and stale grace windows.
func WithClock(now func() time.Time) JWKSOption {
	return func(p *JWKSProvider) {
		if now != nil {
			p.now = now
		}
	}
}

// WithRetryDelay overrides the base backoff delay between JWKS fetch retries.
func WithRetryDelay(d time.Duration) JWKSOption {
	return func(p *JWKSProvider) {
		if d >= 0 {
			p.retryDelay = d
		}
	}
}

// WithRefreshCooldown overrides the minimum interval between forced unknown-kid refreshes.
func WithRefreshCooldown(d time.Duration) JWKSOption {
	return func(p *JWKSProvider) {
		if d >= 0 {
			p.refreshCooldown = d
		}
	}
}

// JWKSProvider fetches and caches signing keys from the configured OIDC issuer.
// It enforces fetch timeouts, bounded retries, single bounded unknown-kid refreshes,
// and a stale-cache grace period during identity provider outages.
type JWKSProvider struct {
	cfg             Config
	httpClient      *http.Client
	fetcher         KeyFunc
	now             func() time.Time
	retryDelay      time.Duration
	refreshCooldown time.Duration

	mu                sync.RWMutex
	cached            any
	fetchedAt         time.Time
	hasCache          bool
	lastForcedRefresh time.Time
	sf                singleflight.Group
}

// NewJWKSProvider creates a resilient JWKS key provider backed by the Auth0 jwks package.
func NewJWKSProvider(cfg Config, opts ...JWKSOption) (*JWKSProvider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	issuerURL, err := url.Parse(cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("auth0: parse issuer URL: %w", err)
	}

	p := &JWKSProvider{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.JWKSFetchTimeout,
		},
		now:             time.Now,
		retryDelay:      defaultJWKSRetryDelay,
		refreshCooldown: defaultJWKSRefreshCooldown,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}

	rawProvider, err := jwks.NewProvider(
		jwks.WithIssuerURL(issuerURL),
		jwks.WithCustomClient(p.httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("auth0: init jwks provider: %w", err)
	}
	p.fetcher = rawProvider.KeyFunc

	return p, nil
}

// fetchAndCache deduplicates concurrent JWKS refreshes via singleflight and updates the cache.
// When force is false, it re-checks cache freshness before fetching to avoid redundant requests.
// The shared fetch is detached from caller cancellation so one cancelled waiter cannot abort it for others.
func (p *JWKSProvider) fetchAndCache(ctx context.Context, force bool) (any, error) {
	ch := p.sf.DoChan("jwks", func() (any, error) {
		if !force {
			p.mu.RLock()
			if p.hasCache && p.now().Sub(p.fetchedAt) < p.cfg.JWKSCacheTTL {
				keys := p.cached
				p.mu.RUnlock()
				return keys, nil
			}
			p.mu.RUnlock()
		}
		fetchCtx := context.WithoutCancel(ctx)
		keys, err := p.fetchWithRetry(fetchCtx)
		if err != nil {
			return nil, err
		}
		p.mu.Lock()
		p.cached = keys
		p.fetchedAt = p.now()
		p.hasCache = true
		p.mu.Unlock()
		return keys, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		return res.Val, res.Err
	}
}

// KeyFunc returns cached signing keys when fresh, refreshes when the TTL has expired,
// and falls back to stale cached keys within the configured grace period during outages.
func (p *JWKSProvider) KeyFunc(ctx context.Context) (any, error) {
	p.mu.RLock()
	if p.hasCache && p.now().Sub(p.fetchedAt) < p.cfg.JWKSCacheTTL {
		keys := p.cached
		p.mu.RUnlock()
		return keys, nil
	}

	p.mu.RUnlock()
	keys, err := p.fetchAndCache(ctx, false)
	if err == nil {
		return keys, nil
	}

	if ctx.Err() == nil {
		p.mu.RLock()
		stale := p.cached
		canUseStale := p.hasCache && p.now().Sub(p.fetchedAt) <= p.cfg.JWKSStaleGrace
		p.mu.RUnlock()
		if canUseStale {
			return stale, nil
		}
	}

	return nil, fmt.Errorf("%w: %v", auth.ErrJWKSUnavailable, err)
}

// Refresh forces a single bounded JWKS reload when a token presents an unknown key ID.
// It reports whether the key set was refreshed; calls within the cooldown window return (false, nil).
func (p *JWKSProvider) Refresh(ctx context.Context) (bool, error) {
	p.mu.Lock()

	now := p.now()
	if !p.lastForcedRefresh.IsZero() && now.Sub(p.lastForcedRefresh) < p.refreshCooldown {
		p.mu.Unlock()
		return false, nil
	}
	p.lastForcedRefresh = now
	p.mu.Unlock()

	_, err := p.fetchAndCache(ctx, true)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (p *JWKSProvider) fetchWithRetry(ctx context.Context) (any, error) {
	attempts := 1 + p.cfg.JWKSMaxRetries
	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		attemptCtx, cancel := context.WithTimeout(ctx, p.cfg.JWKSFetchTimeout)
		keys, err := p.fetcher(attemptCtx)
		cancel()
		if err == nil {
			return keys, nil
		}
		lastErr = err

		if attempt+1 < attempts && p.retryDelay > 0 {
			delay := p.retryDelay * time.Duration(attempt+1)
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
	}

	if lastErr == nil {
		lastErr = errors.New("jwks fetch failed")
	}
	return nil, lastErr
}
