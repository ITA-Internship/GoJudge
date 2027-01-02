package dispatch

import (
	"time"

	"github.com/ITA-Internship/GoJudge/internal/retry"
)

type Config struct {
	PollInterval time.Duration
	BatchSize    int32
	MaxAttempts  int
	BaseBackoff  time.Duration
	MaxBackoff   time.Duration
	PublishRetry retry.Config
}

func DefaultConfig() Config {
	return Config{
		PollInterval: 500 * time.Millisecond,
		BatchSize:    20,
		MaxAttempts:  3,
		BaseBackoff:  1 * time.Second,
		MaxBackoff:   30 * time.Second,
		PublishRetry: retry.Config{
			MaxRetries:      2,
			AttemptTimeout:  2 * time.Second,
			InitialInterval: 100 * time.Millisecond,
			MaxInterval:     500 * time.Millisecond,
		},
	}
}

func MakeValid(cfg *Config) *Config {
	def := DefaultConfig()
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = def.PollInterval
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = def.BatchSize
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = def.MaxAttempts
	}
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = def.BaseBackoff
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = def.MaxBackoff
	}
	return cfg
}
