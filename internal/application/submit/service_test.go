package submit

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

// repoFunc is a submission.Repository made from a function.
type repoFunc func(ctx context.Context, n submission.NewSubmission) (submission.Submission, error)

func (f repoFunc) Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error) {
	return f(ctx, n)
}

func validInput() submission.NewSubmission {
	return submission.NewSubmission{UserID: uuid.New(), ProblemID: uuid.New(), SourceCode: "package main\n"}
}

func TestService_CreateStoresValidInput(t *testing.T) {
	in := validInput()
	want := submission.Submission{ID: uuid.New(), ProblemID: in.ProblemID, State: submission.StateQueued}
	svc := NewService(repoFunc(func(ctx context.Context, got submission.NewSubmission) (submission.Submission, error) {
		if got != in {
			t.Errorf("repository input = %+v, want %+v", got, in)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Error("repository call has no deadline")
		}
		return want, nil
	}))

	got, err := svc.Create(t.Context(), in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got != want {
		t.Fatalf("Create = %+v, want %+v", got, want)
	}
}

func TestService_InvalidInputIsNotStored(t *testing.T) {
	svc := NewService(repoFunc(func(context.Context, submission.NewSubmission) (submission.Submission, error) {
		t.Error("repository must not be called")
		return submission.Submission{}, nil
	}))

	tests := map[string]error{
		" \n": submission.ErrInvalidSource,
		strings.Repeat("x", submission.MaxSourceSize+1): submission.ErrSourceTooLarge,
	}
	for source, want := range tests {
		in := validInput()
		in.SourceCode = source
		if _, err := svc.Create(t.Context(), in); !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}
}

func TestService_RepositoryErrorsAreKept(t *testing.T) {
	for _, want := range []error{
		submission.ErrProblemNotFound,
		submission.ErrAlreadyActive,
		submission.ErrUnavailable,
		context.Canceled,
	} {
		svc := NewService(repoFunc(func(context.Context, submission.NewSubmission) (submission.Submission, error) {
			return submission.Submission{}, want
		}))
		if _, err := svc.Create(t.Context(), validInput()); !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}
}

func TestService_DeadlineIsUnavailable(t *testing.T) {
	svc := NewService(repoFunc(func(ctx context.Context, _ submission.NewSubmission) (submission.Submission, error) {
		<-ctx.Done()
		return submission.Submission{}, ctx.Err()
	}))
	svc.timeout = time.Millisecond

	if _, err := svc.Create(t.Context(), validInput()); !errors.Is(err, submission.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
