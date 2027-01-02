package submission

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

func validInput() submission.NewSubmission {
	return submission.NewSubmission{UserID: uuid.New(), ProblemID: uuid.New(), SourceCode: "package main\n"}
}

func newTestService(t *testing.T) (*Service, *MockRepository) {
	t.Helper()

	repo := NewMockRepository(t)
	svc, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return svc, repo
}

func TestNewService_RequiresRepository(t *testing.T) {
	if _, err := NewService(nil); !errors.Is(err, ErrNilRepository) {
		t.Fatalf("err = %v, want ErrNilRepository", err)
	}
}

func TestService_CreateStoresValidInput(t *testing.T) {
	svc, repo := newTestService(t)
	in := validInput()
	want := submission.Submission{ID: uuid.New(), ProblemID: in.ProblemID, State: submission.StateQueued}
	repo.EXPECT().Create(t.Context(), in).Return(want, nil).Once()

	got, err := svc.Create(t.Context(), in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got != want {
		t.Fatalf("Create = %+v, want %+v", got, want)
	}
}

// The mock has no expectations, so any repository call fails the test.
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
			svc, _ := newTestService(t)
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
			svc, repo := newTestService(t)
			in := validInput()
			repo.EXPECT().Create(t.Context(), in).Return(submission.Submission{}, want).Once()

			if _, err := svc.Create(t.Context(), in); !errors.Is(err, want) {
				t.Fatalf("err = %v, want %v", err, want)
			}
		})
	}
}
