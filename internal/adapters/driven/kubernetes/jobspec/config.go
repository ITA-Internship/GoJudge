package jobspec

import (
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
	ActiveDeadline   time.Duration
	TTLAfterFinished time.Duration
}

type Submission struct {
	ID          uuid.UUID
	TimeLimit   time.Duration
	MemoryLimit resource.Quantity
}

func (c Config) Validate() error {
	// TODO: required fields set, limits positive
	return nil
}

func (s Submission) validate(c Config) error {
	// TODO: ID set, limits positive and within the platform maximum
	return nil
}
