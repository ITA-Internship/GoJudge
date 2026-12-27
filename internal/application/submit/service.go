// Package submit is the application service of F06-01: it validates a new
// submission and stores it as QUEUED (SPEC-F06).
//
// It does not publish to the queue: dispatch belongs to F06-02 and depends on
// DEC-12.
package submit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

// storeTimeout is the deadline of one repository call, the same as in the
// catalogue service.
const storeTimeout = 2 * time.Second

// Service creates submissions.
type Service struct {
	repo    submission.Repository
	timeout time.Duration
}

// NewService returns a Service that uses repo. It panics on a nil repo,
// because that is a wiring bug, not a runtime condition.
func NewService(repo submission.Repository) *Service {
	if repo == nil {
		panic("submit: NewService: nil submission.Repository")
	}
	return &Service{repo: repo, timeout: storeTimeout}
}

// Create validates n and stores it. Invalid input never reaches the
// repository. An exceeded deadline is reported as submission.ErrUnavailable.
func (s *Service) Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error) {
	if err := n.Validate(); err != nil {
		return submission.Submission{}, fmt.Errorf("submit: create: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	created, err := s.repo.Create(ctx, n)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, submission.ErrUnavailable) {
			err = fmt.Errorf("%w: %w", submission.ErrUnavailable, err)
		}
		return submission.Submission{}, fmt.Errorf("submit: create: %w", err)
	}
	return created, nil
}
