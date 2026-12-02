package httpserver

import (
	"strings"
	"testing"
	"time"
)

func mapLookup(m map[string]string) LookupFunc {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestLoadConfig_Valid(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "defaults when nothing is set",
			env:  nil,
			want: Config{
				Addr:              ":8080",
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       15 * time.Second,
				WriteTimeout:      15 * time.Second,
				IdleTimeout:       60 * time.Second,
				ShutdownTimeout:   10 * time.Second,
				ReadinessTimeout:  2 * time.Second,
			},
		},
		{
			name: "every variable overridden",
			env: map[string]string{
				EnvAddr:              "127.0.0.1:9090",
				EnvReadHeaderTimeout: "2s",
				EnvReadTimeout:       "3s",
				EnvWriteTimeout:      "4s",
				EnvIdleTimeout:       "30s",
				EnvShutdownTimeout:   "1500ms",
				EnvReadinessTimeout:  "500ms",
			},
			want: Config{
				Addr:              "127.0.0.1:9090",
				ReadHeaderTimeout: 2 * time.Second,
				ReadTimeout:       3 * time.Second,
				WriteTimeout:      4 * time.Second,
				IdleTimeout:       30 * time.Second,
				ShutdownTimeout:   1500 * time.Millisecond,
				ReadinessTimeout:  500 * time.Millisecond,
			},
		},
		{
			name: "one variable overridden, others keep defaults",
			env:  map[string]string{EnvAddr: "0.0.0.0:9000"},
			want: func() Config {
				c := DefaultConfig()
				c.Addr = "0.0.0.0:9000"
				return c
			}(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadConfig(mapLookup(tc.env))
			if err != nil {
				t.Fatalf("LoadConfig: %v", err)
			}
			if got != tc.want {
				t.Fatalf("cfg = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLoadConfig_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"bad duration", map[string]string{EnvReadTimeout: "fast"}, EnvReadTimeout},
		{"empty duration", map[string]string{EnvIdleTimeout: ""}, EnvIdleTimeout},
		{"zero timeout", map[string]string{EnvWriteTimeout: "0s"}, "WriteTimeout must be greater than zero"},
		{"negative shutdown", map[string]string{EnvShutdownTimeout: "-1s"}, "ShutdownTimeout must be greater than zero"},
		{"zero readiness", map[string]string{EnvReadinessTimeout: "0s"}, "ReadinessTimeout must be greater than zero"},
		{"empty addr", map[string]string{EnvAddr: ""}, "addr must not be empty"},
		{"addr without port", map[string]string{EnvAddr: "localhost"}, "not host:port"},
		{"port out of range", map[string]string{EnvAddr: ":70000"}, "invalid port"},
		{"header longer than read", map[string]string{EnvReadHeaderTimeout: "20s"}, "must not exceed ReadTimeout"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadConfig(mapLookup(tc.env))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name     string
		cfg      Config
		wantErrs []string // empty means the config is valid
	}{
		{
			name: "defaults are valid",
			cfg:  DefaultConfig(),
		},
		{
			name: "zero config reports every field",
			cfg:  Config{},
			wantErrs: []string{
				"addr", "ReadHeaderTimeout", "ReadTimeout", "WriteTimeout",
				"IdleTimeout", "ShutdownTimeout", "ReadinessTimeout",
			},
		},
		{
			name: "highest valid port",
			cfg: func() Config {
				c := DefaultConfig()
				c.Addr = ":65535"
				return c
			}(),
		},
		{
			name: "port above maxPort",
			cfg: func() Config {
				c := DefaultConfig()
				c.Addr = ":65536"
				return c
			}(),
			wantErrs: []string{"invalid port"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if len(tc.wantErrs) == 0 {
				if err != nil {
					t.Fatalf("Validate: unexpected error %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Validate: expected an error, got nil")
			}
			for _, want := range tc.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error does not mention %q: %v", want, err)
				}
			}
		})
	}
}

func TestNew_AppliesEffectiveTimeouts(t *testing.T) {
	cfg := DefaultConfig()
	s, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	tests := []struct {
		name      string
		got, want time.Duration
	}{
		{"ReadHeaderTimeout", s.httpSrv.ReadHeaderTimeout, cfg.ReadHeaderTimeout},
		{"ReadTimeout", s.httpSrv.ReadTimeout, cfg.ReadTimeout},
		{"WriteTimeout", s.httpSrv.WriteTimeout, cfg.WriteTimeout},
		{"IdleTimeout", s.httpSrv.IdleTimeout, cfg.IdleTimeout},
		{"ShutdownTimeout", s.cfg.ShutdownTimeout, cfg.ShutdownTimeout},
		{"ReadinessTimeout", s.cfg.ReadinessTimeout, cfg.ReadinessTimeout},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got <= 0 {
				t.Errorf("%s = %s, want > 0", tc.name, tc.got)
			}
			if tc.got != tc.want {
				t.Errorf("%s = %s, want %s", tc.name, tc.got, tc.want)
			}
		})
	}
}

func TestNew_RejectsInvalidInput(t *testing.T) {
	invalidCfg := DefaultConfig()
	invalidCfg.ShutdownTimeout = 0

	tests := []struct {
		name    string
		cfg     Config
		nilLog  bool
		wantErr string
	}{
		{"invalid config", invalidCfg, false, "ShutdownTimeout"},
		{"nil logger", DefaultConfig(), true, "logger must not be nil"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger := discardLogger()
			if tc.nilLog {
				logger = nil
			}
			_, err := New(tc.cfg, logger)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("New error = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}
