package submission

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ITA-Internship/GoJudge/internal/ports"
)

func validInput() submission.NewSubmission {
	return submission.NewSubmission{UserID: uuid.New(), ProblemID: uuid.New(), SourceCode: "package main\n"}
}

func newTestService(t *testing.T) (*Service, *MockRepository, *MockOutboxRepository, *MockManager) {
	t.Helper()

	repo := NewMockRepository(t)
	outbox := NewMockOutboxRepository(t)
	tx := NewMockManager(t)

	svc, err := NewService(repo, outbox, tx)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return svc, repo, outbox, tx
}

func expectWithinTx(tx *MockManager) {
	tx.EXPECT().WithinTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()
}

func TestNewService_RequiresDependencies(t *testing.T) {
	repo := NewMockRepository(t)
	outbox := NewMockOutboxRepository(t)
	tx := NewMockManager(t)

	tests := []struct {
		name   string
		repo   submission.Repository
		outbox submission.OutboxRepository
		tx     ports.Manager
		want   error
	}{
		{name: "nil repo", repo: nil, outbox: outbox, tx: tx, want: ErrNilRepository},
		{name: "nil outbox", repo: repo, outbox: nil, tx: tx, want: ErrNilOutbox},
		{name: "nil txManager", repo: repo, outbox: outbox, tx: nil, want: ErrNilTxManager},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewService(tc.repo, tc.outbox, tc.tx); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestService_CreateStoresValidInput(t *testing.T) {
	svc, repo, outbox, tx := newTestService(t)
	in := validInput()
	want := submission.Submission{ID: uuid.New(), ProblemID: in.ProblemID, State: submission.StateQueued}

	expectWithinTx(tx)
	repo.EXPECT().Create(mock.Anything, in).Return(want, nil).Once()
	outbox.EXPECT().Enqueue(mock.Anything, submission.SubmissionDispatchEvent{
		SubmissionID: want.ID,
		ProblemID:    want.ProblemID,
		UserID:       in.UserID,
		SubmittedAt:  want.CreatedAt,
	}).Return(nil).Once()

	got, err := svc.Create(t.Context(), in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got != want {
		t.Fatalf("Create = %+v, want %+v", got, want)
	}
}

func TestService_InvalidInputIsNotStored(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   error
	}{
		{name: "blank", source: " \n", want: submission.ErrInvalidSource},
		{name: "too large", source: strings.Repeat("x", submission.MaxSourceSize+1), want: submission.ErrSourceTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _, _ := newTestService(t)
			in := validInput()
			in.SourceCode = tc.source

			if _, err := svc.Create(t.Context(), in); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestService_RepositoryErrorsAreKept(t *testing.T) {
	for _, want := range []error{
		submission.ErrProblemNotFound,
		submission.ErrAlreadyActive,
		submission.ErrUnavailable,
		context.Canceled,
	} {
		t.Run(want.Error(), func(t *testing.T) {
			svc, repo, _, tx := newTestService(t)
			in := validInput()

			expectWithinTx(tx)
			repo.EXPECT().Create(mock.Anything, in).Return(submission.Submission{}, want).Once()

			if _, err := svc.Create(t.Context(), in); !errors.Is(err, want) {
				t.Fatalf("err = %v, want %v", err, want)
			}
		})
	}
}

func TestService_OutboxErrorIsReturned(t *testing.T) {
	svc, repo, outbox, tx := newTestService(t)
	in := validInput()
	created := submission.Submission{
		ID:        uuid.New(),
		ProblemID: in.ProblemID,
		State:     submission.StateQueued,
		CreatedAt: time.Now().UTC(),
	}
	want := errors.New("outbox insert failed")

	expectWithinTx(tx)
	repo.EXPECT().Create(mock.Anything, in).Return(created, nil).Once()
	outbox.EXPECT().Enqueue(mock.Anything, mock.Anything).Return(want).Once()

	if _, err := svc.Create(t.Context(), in); !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}
