package jobspec

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/resource"
)

func validConfig() Config {
	return Config{
		Namespace:        "judge",
		Image:            "gojudge-runner:test",
		RuntimeClass:     "gvisor-nonet",
		MaxTimeLimit:     5 * time.Second,
		MaxMemoryLimit:   resource.MustParse("512Mi"),
		CPULimit:         resource.MustParse("1"),
		TmpSizeLimit:     resource.MustParse("256Mi"),
		ActiveDeadline:   60 * time.Second,
		TTLAfterFinished: 5 * time.Minute,
	}
}

func validSubmission() Submission {
	return Submission{
		ID:          uuid.MustParse("d916c178-d2d9-4f44-96c3-44b5d33a9cfb"),
		TimeLimit:   2 * time.Second,
		MemoryLimit: resource.MustParse("256Mi"),
	}
}

func TestConfigValidate_Valid(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestConfigValidate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr string
	}{
		{"no namespace", func(c *Config) { c.Namespace = "" }, "namespace must not be empty"},
		{"no image", func(c *Config) { c.Image = "" }, "image must not be empty"},
		{"no runtime class", func(c *Config) { c.RuntimeClass = "" }, "runtime class must not be empty"},
		{"no max time limit", func(c *Config) { c.MaxTimeLimit = 0 }, "max time limit must be greater than zero"},
		{"negative max time limit", func(c *Config) { c.MaxTimeLimit = -time.Second }, "max time limit must be greater than zero"},
		{"no active deadline", func(c *Config) { c.ActiveDeadline = 0 }, "active deadline must be greater than zero"},
		{"no ttl", func(c *Config) { c.TTLAfterFinished = 0 }, "TTL after finished must be greater than zero"},
		{"no max memory limit", func(c *Config) { c.MaxMemoryLimit = resource.Quantity{} }, "max memory limit must be greater than zero"},
		{"no cpu limit", func(c *Config) { c.CPULimit = resource.Quantity{} }, "CPU limit must be greater than zero"},
		{"negative cpu limit", func(c *Config) { c.CPULimit = resource.MustParse("-1") }, "CPU limit must be greater than zero"},
		{"no tmp size limit", func(c *Config) { c.TmpSizeLimit = resource.Quantity{} }, "tmp size limit must be greater than zero"},
		{"deadline equal to max time limit", func(c *Config) { c.ActiveDeadline = c.MaxTimeLimit }, "active deadline 5s must be greater than max time limit 5s"},
		{"deadline below max time limit", func(c *Config) { c.ActiveDeadline = time.Second }, "active deadline 1s must be greater than max time limit 5s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := validConfig()
			tc.modify(&c)
			err := c.Validate()
			if err == nil {
				t.Fatal("Validate: expected an error")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestConfigValidate_ReportsEveryField(t *testing.T) {
	err := Config{}.Validate()
	if err == nil {
		t.Fatal("Validate: expected an error")
	}
	for _, field := range []string{
		"namespace", "image", "runtime class",
		"max time limit", "active deadline", "TTL after finished",
		"max memory limit", "CPU limit", "tmp size limit",
	} {
		if !strings.Contains(err.Error(), field) {
			t.Errorf("error does not mention %s: %q", field, err)
		}
	}
}

func TestSubmissionValidate_Valid(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Submission)
	}{
		{"below the maximums", func(*Submission) {}},
		{"time limit equal to the maximum", func(s *Submission) { s.TimeLimit = 5 * time.Second }},
		{"memory limit equal to the maximum", func(s *Submission) { s.MemoryLimit = resource.MustParse("512Mi") }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := validSubmission()
			tc.modify(&s)
			if err := s.validate(validConfig()); err != nil {
				t.Fatalf("validate: %v", err)
			}
		})
	}
}

func TestSubmissionValidate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Submission)
		wantErr string
	}{
		{"no id", func(s *Submission) { s.ID = uuid.Nil }, "submission ID must not be empty"},
		{"no time limit", func(s *Submission) { s.TimeLimit = 0 }, "time limit must be greater than zero"},
		{"time limit above the maximum", func(s *Submission) { s.TimeLimit = 6 * time.Second }, "time limit (6s) must not exceed 5s"},
		{"no memory limit", func(s *Submission) { s.MemoryLimit = resource.Quantity{} }, "memory limit must be greater than zero"},
		{"memory limit above the maximum", func(s *Submission) { s.MemoryLimit = resource.MustParse("1Gi") }, "memory limit (1Gi) must not exceed 512Mi"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := validSubmission()
			tc.modify(&s)
			err := s.validate(validConfig())
			if err == nil {
				t.Fatal("validate: expected an error")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
