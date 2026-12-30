package jobspec

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

var (
	ErrInvalidSubmission = errors.New("invalid submission")
	ErrInvalidLimits     = errors.New("invalid problem limits")
)

type Config struct {
	Namespace        string
	Image            string
	MaxTimeLimit     time.Duration
	MaxMemoryLimit   resource.Quantity
	CPULimit         resource.Quantity
	TmpSizeLimit     resource.Quantity
	OutputLimit      resource.Quantity // stdout and stderr of one run, enforced by the runner
	StartupBudget    time.Duration     // Pod startup
	CompileBudget    time.Duration     // compilation, separate from the problem time limit
	TTLAfterFinished time.Duration
}

func (c Config) Validate() error {
	err := errors.Join(
		dnsLabel("namespace", c.Namespace),
		notEmpty("image", c.Image),
		positiveDuration("max time limit", c.MaxTimeLimit),
		positiveDuration("startup budget", c.StartupBudget),
		positiveDuration("compile budget", c.CompileBudget),
		positiveDuration("TTL after finished", c.TTLAfterFinished),
		positiveQuantity("max memory limit", c.MaxMemoryLimit),
		positiveQuantity("CPU limit", c.CPULimit),
		positiveQuantity("tmp size limit", c.TmpSizeLimit),
		positiveQuantity("output limit", c.OutputLimit),
	)

	if err != nil {
		return fmt.Errorf("invalid job config: %w", err)
	}

	return nil
}

func validateLimits(l problem.Limits, c Config) error {
	err := errors.Join(
		durationWithin("time limit", l.Time, c.MaxTimeLimit),
		quantityWithin("memory limit", memoryQuantity(l), c.MaxMemoryLimit),
	)

	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidLimits, err)
	}

	return nil
}

func notEmpty(name string, val string) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("%s must not be empty", name)
	}

	return nil
}

func dnsLabel(name string, val string) error {
	if err := notEmpty(name, val); err != nil {
		return err
	}

	if errs := validation.IsDNS1123Label(val); len(errs) > 0 {
		return fmt.Errorf("%s %q is invalid: %s", name, val, strings.Join(errs, "; "))
	}

	return nil
}

func notNilUUID(name string, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("%s must not be empty", name)
	}

	return nil
}

func positiveDuration(name string, val time.Duration) error {
	if val <= 0 {
		return fmt.Errorf("%s must be greater than zero, got %s", name, val)
	}

	return nil
}

func positiveQuantity(name string, val resource.Quantity) error {
	if val.Sign() <= 0 {
		return fmt.Errorf("%s must be greater than zero, got %s", name, val.String())
	}

	return nil
}

func durationWithin(name string, val time.Duration, limit time.Duration) error {
	if err := positiveDuration(name, val); err != nil {
		return err
	}

	if val > limit {
		return fmt.Errorf("%s (%s) must not exceed %s", name, val, limit)
	}

	return nil
}

func quantityWithin(name string, val resource.Quantity, limit resource.Quantity) error {
	if err := positiveQuantity(name, val); err != nil {
		return err
	}

	if val.Cmp(limit) > 0 {
		return fmt.Errorf("%s (%s) must not exceed %s", name, val.String(), limit.String())
	}

	return nil
}

func memoryQuantity(l problem.Limits) resource.Quantity {
	return *resource.NewQuantity(l.MemoryBytes, resource.BinarySI)
}
