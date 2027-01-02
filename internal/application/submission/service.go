// Package submission is the application service of F06-01: it validates a new
// submission and stores it as QUEUED (SPEC-F06).
//
// It does not publish to the queue: dispatch belongs to F06-02 and depends on
// DEC-12.
package submission

import (
	"context"
	"errors"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

// ErrNilRepository means NewService was called without a repository.
var ErrNilRepository = errors.New("submission service: repository is required")

// Service creates submissions.
type Service struct {
	repo submission.Repository
}

// NewService returns a Service that uses repo. It returns ErrNilRepository
// when repo is nil, so the application fails at startup.
func NewService(repo submission.Repository) (*Service, error) {
	if repo == nil {
		return nil, ErrNilRepository
	}
	return &Service{repo: repo}, nil
}

// Create validates n and stores it. Invalid input never reaches the
// repository. Errors are the submission domain errors, checked with errors.Is.
func (s *Service) Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error) {
	if err := n.Validate(); err != nil {
		return submission.Submission{}, fmt.Errorf("create submission: %w", err)
	}

	created, err := s.repo.Create(ctx, n)
	if err != nil {
		return submission.Submission{}, fmt.Errorf("create submission: %w", err)
	}
	return created, nil
}
