package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultAllowedClockSkew = 30 * time.Second
	DefaultJWKSCacheTTL     = 5 * time.Minute
	DefaultJWKSStaleGrace   = 24 * time.Hour
	DefaultJWKSFetchTimeout = 5 * time.Second
	DefaultJWKSMaxRetries   = 3
)

// Config holds Auth0 JWT validation and JWKS caching settings.
type Config struct {
	Issuer           string
	Audience         string
	AllowedClockSkew time.Duration
	JWKSCacheTTL     time.Duration
	JWKSStaleGrace   time.Duration
	JWKSFetchTimeout time.Duration
	JWKSMaxRetries   int
}

// DefaultConfig returns a Config populated with standard defaults for the given issuer and audience.
func DefaultConfig(issuer, audience string) Config {
	return Config{
		Issuer:           issuer,
		Audience:         audience,
		AllowedClockSkew: DefaultAllowedClockSkew,
		JWKSCacheTTL:     DefaultJWKSCacheTTL,
		JWKSStaleGrace:   DefaultJWKSStaleGrace,
		JWKSFetchTimeout: DefaultJWKSFetchTimeout,
		JWKSMaxRetries:   DefaultJWKSMaxRetries,
	}
}

// Validate checks that all required settings are present and within valid bounds.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Issuer) == "" {
		return errors.New("auth: issuer is required")
	}
	u, err := url.Parse(c.Issuer)
	if err != nil {
		return fmt.Errorf("auth: invalid issuer URL: %w", err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("auth: issuer must be an http or https URL with a host")
	}
	if strings.TrimSpace(c.Audience) == "" {
		return errors.New("auth: audience is required")
	}
	if c.AllowedClockSkew < 0 {
		return errors.New("auth: allowed clock skew must be non-negative")
	}
	if c.JWKSCacheTTL <= 0 {
		return errors.New("auth: JWKS cache TTL must be positive")
	}
	if c.JWKSStaleGrace <= 0 {
		return errors.New("auth: JWKS stale grace must be positive")
	}
	if c.JWKSFetchTimeout <= 0 {
		return errors.New("auth: JWKS fetch timeout must be positive")
	}
	if c.JWKSMaxRetries < 0 {
		return errors.New("auth: JWKS max retries must be non-negative")
	}
	return nil
}
