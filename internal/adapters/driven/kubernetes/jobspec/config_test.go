package jobspec

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

func validConfig() Config {
	return Config{
		Namespace:        "judge",
		Image:            "gojudge-runner:test",
		MaxTimeLimit:     5 * time.Second,
		MaxMemoryLimit:   resource.MustParse("512Mi"),
		CPULimit:         resource.MustParse("1"),
		TmpSizeLimit:     resource.MustParse("256Mi"),
		OutputLimit:      resource.MustParse("1Mi"),
		StartupBudget:    10 * time.Second,
		CompileBudget:    20 * time.Second,
		TTLAfterFinished: 5 * time.Minute,
	}
}

var testSubmissionID = uuid.MustParse("d916c178-d2d9-4f44-96c3-44b5d33a9cfb")

var testSubmission = submission.Submission{
	ID:        testSubmissionID,
	ProblemID: uuid.MustParse("5f1c2b7e-3a4d-4e8f-9b0c-1d2e3f4a5b6c"),
}

func validLimits() problem.Limits {
	return problem.Limits{
		Time:        2 * time.Second,
		MemoryBytes: 256 << 20,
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
		{"blank namespace", func(c *Config) { c.Namespace = "  " }, "namespace must not be empty"},
		{"invalid namespace", func(c *Config) { c.Namespace = "Bad_Name" }, `namespace "Bad_Name" is invalid`},
		{"no image", func(c *Config) { c.Image = "" }, "image must not be empty"},
		{"blank image", func(c *Config) { c.Image = " \t" }, "image must not be empty"},
		{"no max time limit", func(c *Config) { c.MaxTimeLimit = 0 }, "max time limit must be greater than zero"},
		{"negative max time limit", func(c *Config) { c.MaxTimeLimit = -time.Second }, "max time limit must be greater than zero"},
		{"no startup budget", func(c *Config) { c.StartupBudget = 0 }, "startup budget must be greater than zero"},
		{"no ttl", func(c *Config) { c.TTLAfterFinished = 0 }, "TTL after finished must be greater than zero"},
		{"no max memory limit", func(c *Config) { c.MaxMemoryLimit = resource.Quantity{} }, "max memory limit must be greater than zero"},
		{"no cpu limit", func(c *Config) { c.CPULimit = resource.Quantity{} }, "CPU limit must be greater than zero"},
		{"negative cpu limit", func(c *Config) { c.CPULimit = resource.MustParse("-1") }, "CPU limit must be greater than zero"},
		{"no tmp size limit", func(c *Config) { c.TmpSizeLimit = resource.Quantity{} }, "tmp size limit must be greater than zero"},
		{"no compile budget", func(c *Config) { c.CompileBudget = 0 }, "compile budget must be greater than zero"},
		{"no output limit", func(c *Config) { c.OutputLimit = resource.Quantity{} }, "output limit must be greater than zero"},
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
		"namespace", "image",
		"max time limit", "startup budget", "TTL after finished",
		"max memory limit", "CPU limit", "tmp size limit",
	} {
		if !strings.Contains(err.Error(), field) {
			t.Errorf("error does not mention %s: %q", field, err)
		}
	}
}

func TestLimitsValidate_Valid(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*problem.Limits)
	}{
		{"below the maximums", func(*problem.Limits) {}},
		{"time limit equal to the maximum", func(l *problem.Limits) { l.Time = 5 * time.Second }},
		{"memory limit equal to the maximum", func(l *problem.Limits) { l.MemoryBytes = 512 << 20 }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := validLimits()
			tc.modify(&l)
			if err := validateLimits(l, validConfig()); err != nil {
				t.Fatalf("validate: %v", err)
			}
		})
	}
}

func TestLimitsValidate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*problem.Limits)
		wantErr string
	}{
		{"no time limit", func(l *problem.Limits) { l.Time = 0 }, "time limit must be greater than zero"},
		{"time limit above the maximum", func(l *problem.Limits) { l.Time = 6 * time.Second }, "time limit (6s) must not exceed 5s"},
		{"no memory limit", func(l *problem.Limits) { l.MemoryBytes = 0 }, "memory limit must be greater than zero"},
		{"memory limit above the maximum", func(l *problem.Limits) { l.MemoryBytes = 1 << 30 }, "memory limit (1Gi) must not exceed 512Mi"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := validLimits()
			tc.modify(&l)
			err := validateLimits(l, validConfig())
			if !errors.Is(err, ErrInvalidLimits) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidLimits)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
