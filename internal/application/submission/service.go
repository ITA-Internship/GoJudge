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
	"github.com/ITA-Internship/GoJudge/internal/ports"
)

var (
	// ErrNilRepository means NewService was called without a repository.
	ErrNilRepository = errors.New("submission service: repository is required")
	// ErrNilOutbox means NewService was called without an outbox repository.
	ErrNilOutbox = errors.New("submission service: outbox repository is required")
	// ErrNilTxManager means NewService was called without a transaction manager.
	ErrNilTxManager = errors.New("submission service: transaction manager is required")
)

// Service creates submissions.
type Service struct {
	repo      submission.Repository
	outbox    submission.OutboxRepository
	txManager ports.Manager
}

// NewService returns a Service that uses repo. It returns ErrNilRepository
// when repo is nil, so the application fails at startup.
func NewService(
	repo submission.Repository,
	outbox submission.OutboxRepository,
	txManager ports.Manager,
) (*Service, error) {
	if repo == nil {
		return nil, ErrNilRepository
	}
	if outbox == nil {
		return nil, ErrNilOutbox
	}
	if txManager == nil {
		return nil, ErrNilTxManager
	}
	return &Service{
		repo:      repo,
		outbox:    outbox,
		txManager: txManager,
	}, nil
}

// Create validates n and stores it. Invalid input never reaches the
// repository. Errors are the submission domain errors, checked with errors.Is.
func (s *Service) Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error) {
	if err := n.Validate(); err != nil {
		return submission.Submission{}, fmt.Errorf("create submission: %w", err)
	}

	var created submission.Submission
	err := s.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		var txErr error
		created, txErr = s.repo.Create(txCtx, n)
		if txErr != nil {
			return txErr
		}

		return s.outbox.Enqueue(txCtx, submission.SubmissionDispatchEvent{
			SubmissionID: created.ID,
			ProblemID:    created.ProblemID,
			UserID:       n.UserID,
			SubmittedAt:  created.CreatedAt,
		})
	})
	if err != nil {
		return submission.Submission{}, fmt.Errorf("create submission: %w", err)
	}

	return created, nil
}
