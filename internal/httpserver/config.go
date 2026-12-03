package httpserver

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

// Environment variables read by LoadConfig. An unset variable keeps its
// default. A set variable (even an empty one) must hold a valid value.
const (
	EnvAddr              = "GOJUDGE_HTTP_ADDR"
	EnvReadHeaderTimeout = "GOJUDGE_HTTP_READ_HEADER_TIMEOUT"
	EnvReadTimeout       = "GOJUDGE_HTTP_READ_TIMEOUT"
	EnvWriteTimeout      = "GOJUDGE_HTTP_WRITE_TIMEOUT"
	EnvIdleTimeout       = "GOJUDGE_HTTP_IDLE_TIMEOUT"
	EnvShutdownTimeout   = "GOJUDGE_HTTP_SHUTDOWN_TIMEOUT"
	EnvReadinessTimeout  = "GOJUDGE_HTTP_READINESS_TIMEOUT"
)

// Default values. Documented in docs/architecture/http-server.md.
const (
	DefaultAddr              = ":8080"
	DefaultReadHeaderTimeout = 5 * time.Second
	DefaultReadTimeout       = 15 * time.Second
	DefaultWriteTimeout      = 15 * time.Second
	DefaultIdleTimeout       = 60 * time.Second
	DefaultShutdownTimeout   = 10 * time.Second
	DefaultReadinessTimeout  = 2 * time.Second
)

// maxPort is the largest valid TCP port number.
const maxPort = 65535

// Config holds the HTTP server settings.
type Config struct {
	Addr              string        // listen address, host:port
	ReadHeaderTimeout time.Duration // http.Server.ReadHeaderTimeout
	ReadTimeout       time.Duration // http.Server.ReadTimeout
	WriteTimeout      time.Duration // http.Server.WriteTimeout
	IdleTimeout       time.Duration // http.Server.IdleTimeout
	ShutdownTimeout   time.Duration // graceful-shutdown deadline
	ReadinessTimeout  time.Duration // limit for all readiness checks of one /readyz request
}

// DefaultConfig returns the documented defaults.
func DefaultConfig() Config {
	return Config{
		Addr:              DefaultAddr,
		ReadHeaderTimeout: DefaultReadHeaderTimeout,
		ReadTimeout:       DefaultReadTimeout,
		WriteTimeout:      DefaultWriteTimeout,
		IdleTimeout:       DefaultIdleTimeout,
		ShutdownTimeout:   DefaultShutdownTimeout,
		ReadinessTimeout:  DefaultReadinessTimeout,
	}
}

// durationField links a Config duration to its field name and environment
// variable. Validate and LoadConfig share this list.
type durationField struct {
	name string
	env  string
	ptr  *time.Duration
}

func (c *Config) durationFields() []durationField {
	return []durationField{
		{"ReadHeaderTimeout", EnvReadHeaderTimeout, &c.ReadHeaderTimeout},
		{"ReadTimeout", EnvReadTimeout, &c.ReadTimeout},
		{"WriteTimeout", EnvWriteTimeout, &c.WriteTimeout},
		{"IdleTimeout", EnvIdleTimeout, &c.IdleTimeout},
		{"ShutdownTimeout", EnvShutdownTimeout, &c.ShutdownTimeout},
		{"ReadinessTimeout", EnvReadinessTimeout, &c.ReadinessTimeout},
	}
}

// Validate reports every invalid field in one error.
func (c Config) Validate() error {
	var errs []error

	if err := validateAddr(c.Addr); err != nil {
		errs = append(errs, err)
	}

	for _, d := range c.durationFields() {
		if *d.ptr <= 0 {
			errs = append(errs, fmt.Errorf("%s must be greater than zero, got %s", d.name, *d.ptr))
		}
	}

	if c.ReadHeaderTimeout > 0 && c.ReadTimeout > 0 && c.ReadHeaderTimeout > c.ReadTimeout {
		errs = append(errs, fmt.Errorf("ReadHeaderTimeout (%s) must not exceed ReadTimeout (%s)",
			c.ReadHeaderTimeout, c.ReadTimeout))
	}

	if len(errs) > 0 {
		return fmt.Errorf("invalid http server config: %w", errors.Join(errs...))
	}
	return nil
}

func validateAddr(addr string) error {
	if addr == "" {
		return errors.New("addr must not be empty")
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("addr %q is not host:port: %w", addr, err)
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 0 || p > maxPort {
		return fmt.Errorf("addr %q has an invalid port", addr)
	}
	return nil
}

// LookupFunc matches os.LookupEnv. Tests pass a map-backed function.
type LookupFunc func(key string) (string, bool)

// LoadConfig starts from DefaultConfig, applies any variables that are set,
// and validates the result.
func LoadConfig(lookup LookupFunc) (Config, error) {
	cfg := DefaultConfig()
	var errs []error

	if v, ok := lookup(EnvAddr); ok {
		cfg.Addr = v
	}

	for _, d := range cfg.durationFields() {
		v, ok := lookup(d.env)
		if !ok {
			continue
		}
		parsed, err := time.ParseDuration(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.env, err))
			continue
		}
		*d.ptr = parsed
	}

	if len(errs) > 0 {
		return Config{}, fmt.Errorf("invalid http server config: %w", errors.Join(errs...))
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
