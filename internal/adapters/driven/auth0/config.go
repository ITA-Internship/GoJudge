package auth0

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
	Issuer                      string
	Audience                    string
	AllowedClockSkew            time.Duration
	JWKSCacheTTL                time.Duration
	JWKSStaleGrace              time.Duration
	JWKSFetchTimeout            time.Duration
	JWKSMaxRetries              int
	AllowInsecureHTTPForTesting bool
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
		return errors.New("auth0: issuer is required")
	}
	u, err := url.Parse(c.Issuer)
	if err != nil {
		return fmt.Errorf("auth0: invalid issuer URL: %w", err)
	}
	schemeAllowed := u.Scheme == "https" || (c.AllowInsecureHTTPForTesting && u.Scheme == "http")
	if !schemeAllowed || u.Host == "" {
		return errors.New("auth0: issuer must be an https URL with a host")
	}
	if !strings.HasSuffix(c.Issuer, "/") {
		return errors.New("auth0: issuer must end with a trailing slash")
	}
	if strings.TrimSpace(c.Audience) == "" {
		return errors.New("auth0: audience is required")
	}
	if c.AllowedClockSkew < 0 {
		return errors.New("auth0: allowed clock skew must be non-negative")
	}
	if c.JWKSCacheTTL <= 0 {
		return errors.New("auth0: JWKS cache TTL must be positive")
	}
	if c.JWKSStaleGrace <= 0 {
		return errors.New("auth0: JWKS stale grace must be positive")
	}
	if c.JWKSFetchTimeout <= 0 {
		return errors.New("auth0: JWKS fetch timeout must be positive")
	}
	if c.JWKSMaxRetries < 0 {
		return errors.New("auth0: JWKS max retries must be non-negative")
	}
	return nil
}
