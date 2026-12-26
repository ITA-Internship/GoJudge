package auth0

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/auth0/go-jwt-middleware/v3/jwks"
	"github.com/cenkalti/backoff/v5"
	"golang.org/x/sync/singleflight"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/retry"
)

const (
	defaultJWKSRetryDelay      = 100 * time.Millisecond
	defaultJWKSRefreshCooldown = 10 * time.Second

	sfKeyFetch   = "jwks-fetch"
	sfKeyRefresh = "jwks-refresh"

	jwksDeadlineSlack = 500 * time.Millisecond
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
	cachedSeq         uint64
	lastForcedRefresh time.Time
	nextFetchSeq      atomic.Uint64
	sf                singleflight.Group
}

// NewJWKSProvider creates a resilient JWKS key provider backed by the Auth0 jwks package.
func NewJWKSProvider(cfg Config, opts ...JWKSOption) (*JWKSProvider, error) {
	const op = "auth0.NewJWKSProvider"

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	issuerURL, err := url.Parse(cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("%s: parse issuer URL: %w", op, err)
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
		return nil, fmt.Errorf("%s: init jwks provider: %w", op, err)
	}
	p.fetcher = rawProvider.KeyFunc

	return p, nil
}

// fetchAndCache deduplicates concurrent JWKS refreshes via singleflight and updates the cache.
// Normal fetches and forced unknown-kid refreshes use distinct singleflight keys so a forced
// refresh never joins a pre-rotation fetch that is already in flight.
// The shared fetch is detached from caller cancellation so one cancelled waiter cannot abort it for others.
func (p *JWKSProvider) fetchAndCache(ctx context.Context, force bool) (any, error) {
	sfKey := sfKeyFetch
	if force {
		sfKey = sfKeyRefresh
	}

	ch := p.sf.DoChan(sfKey, func() (any, error) {
		if !force {
			p.mu.RLock()
			if p.hasCache && p.now().Sub(p.fetchedAt) < p.cfg.JWKSCacheTTL {
				keys := p.cached
				p.mu.RUnlock()
				return keys, nil
			}
			p.mu.RUnlock()
		}

		seq := p.nextFetchSeq.Add(1)
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), p.sharedFetchTimeout())
		defer cancel()
		keys, err := p.fetchWithRetry(fetchCtx)
		if err != nil {
			return nil, err
		}

		p.mu.Lock()
		if !p.hasCache || seq > p.cachedSeq {
			p.cached = keys
			p.fetchedAt = p.now()
			p.hasCache = true
			p.cachedSeq = seq
		} else {
			keys = p.cached
		}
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

// sharedFetchTimeout derives the shared fetch deadline from the configured attempt timeout,
// retry count, and worst-case exponential backoff delays so configured retries are honoured.
func (p *JWKSProvider) sharedFetchTimeout() time.Duration {
	attempts := p.cfg.JWKSMaxRetries + 1
	total := time.Duration(attempts) * p.cfg.JWKSFetchTimeout

	if p.retryDelay > 0 && p.cfg.JWKSMaxRetries > 0 {
		interval := p.retryDelay
		maxJitterFactor := 1 + backoff.DefaultRandomizationFactor
		for range p.cfg.JWKSMaxRetries {
			total += time.Duration(math.Ceil(float64(interval) * maxJitterFactor))
			if float64(interval) >= float64(backoff.DefaultMaxInterval)/backoff.DefaultMultiplier {
				interval = backoff.DefaultMaxInterval
			} else {
				interval = time.Duration(float64(interval) * backoff.DefaultMultiplier)
			}
		}
	}

	return total + jwksDeadlineSlack
}

// KeyFunc returns cached signing keys when fresh, refreshes when the TTL has expired,
// and falls back to stale cached keys within the configured grace period during outages.
func (p *JWKSProvider) KeyFunc(ctx context.Context) (any, error) {
	const op = "JWKSProvider.KeyFunc"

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

	if ctx.Err() != nil {
		return nil, fmt.Errorf("%s: %w: %w", op, auth.ErrJWKSUnavailable, err)
	}

	p.mu.RLock()
	stale := p.cached
	canUseStale := p.hasCache && p.now().Sub(p.fetchedAt) <= p.cfg.JWKSStaleGrace
	p.mu.RUnlock()
	if canUseStale {
		return stale, nil
	}

	return nil, fmt.Errorf("%s: %w: %w", op, auth.ErrJWKSUnavailable, err)
}

// Refresh forces a single bounded JWKS reload when a token presents an unknown key ID.
// It reports whether the key set was refreshed; calls within the cooldown window return (false, nil).
func (p *JWKSProvider) Refresh(ctx context.Context) (bool, error) {
	const op = "JWKSProvider.Refresh"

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
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return true, nil
}

func (p *JWKSProvider) fetchWithRetry(ctx context.Context) (any, error) {
	return retry.Do(ctx, retry.Config{
		MaxRetries:      p.cfg.JWKSMaxRetries,
		AttemptTimeout:  p.cfg.JWKSFetchTimeout,
		InitialInterval: p.retryDelay,
	}, p.fetcher)
}
