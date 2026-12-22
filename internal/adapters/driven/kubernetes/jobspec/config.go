package jobspec

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/resource"
)

type Config struct {
	Namespace        string
	Image            string
	RuntimeClass     string // gVisor with network=none
	MaxTimeLimit     time.Duration
	MaxMemoryLimit   resource.Quantity
	CPULimit         resource.Quantity
	TmpSizeLimit     resource.Quantity
	ActiveDeadline   time.Duration // covers Pod startup, compilation and tests
	TTLAfterFinished time.Duration
}

type Submission struct {
	ID          uuid.UUID
	TimeLimit   time.Duration
	MemoryLimit resource.Quantity
}

func (c Config) Validate() error {
	err := errors.Join(
		notEmpty("namespace", c.Namespace),
		notEmpty("image", c.Image),
		notEmpty("runtime class", c.RuntimeClass),
		positiveDuration("max time limit", c.MaxTimeLimit),
		positiveDuration("active deadline", c.ActiveDeadline),
		positiveDuration("TTL after finished", c.TTLAfterFinished),
		positiveQuantity("max memory limit", c.MaxMemoryLimit),
		positiveQuantity("CPU limit", c.CPULimit),
		positiveQuantity("tmp size limit", c.TmpSizeLimit),
		deadlineAboveTimeLimit(c.ActiveDeadline, c.MaxTimeLimit),
	)

	if err != nil {
		return fmt.Errorf("invalid job config: %w", err)
	}

	return nil
}

func (s Submission) validate(c Config) error {
	err := errors.Join(
		notNilUUID("submission ID", s.ID),
		durationWithin("time limit", s.TimeLimit, c.MaxTimeLimit),
		quantityWithin("memory limit", s.MemoryLimit, c.MaxMemoryLimit),
	)

	if err != nil {
		return fmt.Errorf("invalid submission: %w", err)
	}

	return nil
}

func notEmpty(name string, val string) error {
	if val == "" {
		return fmt.Errorf("%s must not be empty", name)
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

func deadlineAboveTimeLimit(deadline time.Duration, timeLimit time.Duration) error {
	if deadline > 0 && timeLimit > 0 && deadline <= timeLimit {
		return fmt.Errorf("active deadline %s must be greater than max time limit %s", deadline, timeLimit)
	}

	return nil
}
