package ports

import (
	"context"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

// SubmissionService evaluates one submission taken from the queue
type SubmissionService interface {
	Evaluate(ctx context.Context, sub submission.Submission) error
}

// JobRunner runs one submission and returns its result
type JobRunner interface {
	Run(ctx context.Context, sub submission.Submission, limits problem.Limits) (submission.Result, error)
}
