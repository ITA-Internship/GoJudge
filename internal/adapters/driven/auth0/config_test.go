package auth0

import (
	"testing"
	"time"
)

func TestConfigValidate(t *testing.T) {
	base := DefaultConfig("https://example.us.auth0.com/", "https://gojudge-api")

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid default config",
			wantErr: false,
		},
		{
			name: "valid https issuer and zero skew/retries",
			mutate: func(c *Config) {
				c.AllowedClockSkew = 0
				c.JWKSMaxRetries = 0
			},
			wantErr: false,
		},
		{
			name: "valid http issuer with testing opt-in",
			mutate: func(c *Config) {
				c.Issuer = "http://localhost:8080/"
				c.AllowInsecureHTTPForTesting = true
			},
			wantErr: false,
		},
		{
			name:    "http issuer rejected by default",
			mutate:  func(c *Config) { c.Issuer = "http://localhost:8080/" },
			wantErr: true,
		},
		{
			name:    "https issuer missing trailing slash",
			mutate:  func(c *Config) { c.Issuer = "https://example.us.auth0.com" },
			wantErr: true,
		},
		{
			name: "http issuer missing trailing slash even with testing opt-in",
			mutate: func(c *Config) {
				c.Issuer = "http://localhost:8080"
				c.AllowInsecureHTTPForTesting = true
			},
			wantErr: true,
		},
		{
			name:    "empty issuer",
			mutate:  func(c *Config) { c.Issuer = "   " },
			wantErr: true,
		},
		{
			name:    "malformed issuer URL",
			mutate:  func(c *Config) { c.Issuer = "://bad-url" },
			wantErr: true,
		},
		{
			name:    "unsupported issuer scheme",
			mutate:  func(c *Config) { c.Issuer = "ftp://example.com/" },
			wantErr: true,
		},
		{
			name: "unsupported issuer scheme even with testing opt-in",
			mutate: func(c *Config) {
				c.Issuer = "ftp://example.com/"
				c.AllowInsecureHTTPForTesting = true
			},
			wantErr: true,
		},
		{
			name:    "issuer missing host",
			mutate:  func(c *Config) { c.Issuer = "https:///" },
			wantErr: true,
		},
		{
			name:    "empty audience",
			mutate:  func(c *Config) { c.Audience = "   " },
			wantErr: true,
		},
		{
			name:    "negative clock skew",
			mutate:  func(c *Config) { c.AllowedClockSkew = -1 * time.Second },
			wantErr: true,
		},
		{
			name:    "non-positive JWKS cache TTL",
			mutate:  func(c *Config) { c.JWKSCacheTTL = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive JWKS stale grace",
			mutate:  func(c *Config) { c.JWKSStaleGrace = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive JWKS fetch timeout",
			mutate:  func(c *Config) { c.JWKSFetchTimeout = -1 * time.Second },
			wantErr: true,
		},
		{
			name:    "negative JWKS max retries",
			mutate:  func(c *Config) { c.JWKSMaxRetries = -1 },
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			if tc.mutate != nil {
				tc.mutate(&cfg)
			}

			err := cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}
