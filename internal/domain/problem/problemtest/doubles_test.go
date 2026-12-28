package problemtest_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem/problemtest"
	"github.com/google/uuid"
)

func TestStubRepository_NilFunctionsFail(t *testing.T) {
	stub := &problemtest.StubRepository{}

	if _, err := stub.Create(context.Background(), problem.NewProblem{}); !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("Create: err = %v, want ErrStoreDown", err)
	}
	if _, err := stub.ListPublished(context.Background(), nil, 10); !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("ListPublished: err = %v, want ErrStoreDown", err)
	}
	if stub.CreateCalls() != 1 || stub.ListCalls() != 1 {
		t.Fatalf("calls = %d create, %d list, want 1 and 1", stub.CreateCalls(), stub.ListCalls())
	}
}

func TestStubRepository_CallsFunctions(t *testing.T) {
	want := problem.Problem{ID: uuid.New(), Title: "T", Difficulty: 800, Status: problem.StatusDraft}
	rows := problemtest.Summaries(2)
	stub := &problemtest.StubRepository{
		CreateFn: func(context.Context, problem.NewProblem) (problem.Problem, error) { return want, nil },
		ListFn: func(context.Context, *problem.Cursor, int32) ([]problem.Summary, error) {
			return rows, nil
		},
	}

	got, err := stub.Create(context.Background(), problem.NewProblem{})
	if err != nil || got != want {
		t.Fatalf("Create = %+v, %v, want %+v", got, err, want)
	}
	list, err := stub.ListPublished(context.Background(), nil, 10)
	if err != nil || !slices.Equal(list, rows) {
		t.Fatalf("ListPublished = %+v, %v, want %+v", list, err, rows)
	}
}

func TestBlockingRepository_WaitsForContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	repo := problemtest.BlockingRepository{}

	if _, err := repo.Create(ctx, problem.NewProblem{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Create: err = %v, want DeadlineExceeded", err)
	}
	if _, err := repo.ListPublished(ctx, nil, 10); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ListPublished: err = %v, want DeadlineExceeded", err)
	}
}

func TestFakeRepository_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	repo := problemtest.NewFakeRepository()

	if _, err := repo.Create(ctx, problem.NewProblem{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create: err = %v, want Canceled", err)
	}
	if _, err := repo.ListPublished(ctx, nil, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListPublished: err = %v, want Canceled", err)
	}
}

func TestSummaries(t *testing.T) {
	got := problemtest.Summaries(3)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, s := range got {
		if s.ID == uuid.Nil || s.Difficulty != 800 {
			t.Fatalf("summary %d = %+v", i, s)
		}
	}
	if got[0].Title != "P001" || got[2].Title != "P003" {
		t.Fatalf("titles = %q..%q, want P001..P003", got[0].Title, got[2].Title)
	}
}
