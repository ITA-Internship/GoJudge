package problem_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/problem"
	"github.com/ITA-Internship/GoJudge/internal/problem/problemtest"
)

// The SPEC-F02 scenarios (published only, order, pages, empty) run against
// the in-memory Store. The same suite runs against PostgreSQL in
// repository_integration_test.go.
func TestRepository_FakeStore(t *testing.T) {
	problemtest.RunStoreSuite(t, func(*testing.T) problem.Store {
		return problemtest.NewFakeStore()
	})
}

func TestListPublished_RejectsInvalidLimit(t *testing.T) {
	for _, limit := range []int{-1, 0, problem.MaxPageSize + 1} {
		store := &problemtest.StubStore{}
		repo := problem.NewRepository(store)

		page, err := repo.ListPublished(context.Background(), problem.PageRequest{Limit: limit})
		if !errors.Is(err, problem.ErrInvalidPageRequest) {
			t.Fatalf("limit %d: err = %v, want ErrInvalidPageRequest", limit, err)
		}
		if page.Problems != nil || page.Next != nil {
			t.Fatalf("limit %d: page = %+v on error, want zero Page", limit, page)
		}
		if store.ListCalls() != 0 {
			t.Fatalf("limit %d: store called for an invalid request", limit)
		}
	}
}

func TestListPublished_ReadsOneExtraRowAndPassesCursor(t *testing.T) {
	after := &problem.Cursor{Difficulty: 900, Title: "Alpha", ID: "id-1"}
	var gotAfter *problem.Cursor
	var gotLimit int
	store := &problemtest.StubStore{ListFn: func(_ context.Context, a *problem.Cursor, limit int) ([]problem.Summary, error) {
		gotAfter, gotLimit = a, limit
		return nil, nil
	}}

	if _, err := problem.NewRepository(store).ListPublished(context.Background(),
		problem.PageRequest{After: after, Limit: 10}); err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if gotLimit != 11 {
		t.Fatalf("store limit = %d, want 11 (page size + 1)", gotLimit)
	}
	if gotAfter == nil || *gotAfter != *after {
		t.Fatalf("store cursor = %v, want %v", gotAfter, after)
	}
}

func TestListPublished_NextCursorWhenMoreRows(t *testing.T) {
	rows := problemtest.Summaries(4)
	store := &problemtest.StubStore{ListFn: func(context.Context, *problem.Cursor, int) ([]problem.Summary, error) {
		return rows, nil
	}}

	page, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 3})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(page.Problems, rows[:3]) {
		t.Fatalf("problems = %+v, want the first 3 rows", page.Problems)
	}
	if want := problem.CursorOf(rows[2]); page.Next == nil || *page.Next != want {
		t.Fatalf("next = %v, want cursor of the last returned row %v", page.Next, want)
	}
}

func TestListPublished_NoNextCursorOnLastPage(t *testing.T) {
	rows := problemtest.Summaries(3)
	store := &problemtest.StubStore{ListFn: func(context.Context, *problem.Cursor, int) ([]problem.Summary, error) {
		return rows, nil
	}}

	page, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 3})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(page.Problems, rows) || page.Next != nil {
		t.Fatalf("page = %+v (next %v), want all rows and no next", page.Problems, page.Next)
	}
}

func TestListPublished_EmptyIsNonNil(t *testing.T) {
	store := &problemtest.StubStore{ListFn: func(context.Context, *problem.Cursor, int) ([]problem.Summary, error) {
		return nil, nil
	}}

	page, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if page.Problems == nil || len(page.Problems) != 0 || page.Next != nil {
		t.Fatalf("page = %#v, want empty non-nil list and no next", page)
	}
}

// FR-13: an unexpected store error is returned (500), not ErrUnavailable,
// and no data is returned with it.
func TestListPublished_UnexpectedError(t *testing.T) {
	store := &problemtest.StubStore{ListFn: func(context.Context, *problem.Cursor, int) ([]problem.Summary, error) {
		return problemtest.Summaries(2), problemtest.ErrStoreDown
	}}

	page, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 20})
	if !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("err = %v, want wrapping ErrStoreDown", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}
	if page.Problems != nil || page.Next != nil {
		t.Fatalf("page = %+v on error, want zero Page", page)
	}
}

// FR-13: a store that reports unavailability keeps the mark (503).
func TestListPublished_StoreUnavailable(t *testing.T) {
	store := &problemtest.StubStore{ListFn: func(context.Context, *problem.Cursor, int) ([]problem.Summary, error) {
		return nil, errors.Join(problem.ErrUnavailable, problemtest.ErrStoreDown)
	}}

	_, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 20})
	if !errors.Is(err, problem.ErrUnavailable) || !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("err = %v, want ErrUnavailable wrapping the store error", err)
	}
}

// FR-13, SPEC-F02 AC-06: a call that exceeds the deadline is ErrUnavailable.
func TestListPublished_DeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	page, err := problem.NewRepository(problemtest.BlockingStore{}).ListPublished(ctx, problem.PageRequest{Limit: 20})
	if !errors.Is(err, problem.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want ErrUnavailable and DeadlineExceeded", err)
	}
	if page.Problems != nil {
		t.Fatalf("page = %+v on error, want zero Page", page)
	}
}

// NFR-05: the repository itself bounds the store call by QueryTimeout, even
// when the caller's context has no deadline.
func TestListPublished_AppliesQueryTimeout(t *testing.T) {
	var deadline time.Time
	var ok bool
	store := &problemtest.StubStore{ListFn: func(ctx context.Context, _ *problem.Cursor, _ int) ([]problem.Summary, error) {
		deadline, ok = ctx.Deadline()
		return nil, nil
	}}

	before := time.Now()
	if _, err := problem.NewRepository(store).ListPublished(context.Background(), problem.PageRequest{Limit: 20}); err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	after := time.Now()
	if !ok {
		t.Fatal("store context has no deadline")
	}
	if deadline.Before(before.Add(problem.QueryTimeout)) || deadline.After(after.Add(problem.QueryTimeout)) {
		t.Fatalf("deadline %v is not QueryTimeout (%v) after the call", deadline, problem.QueryTimeout)
	}
}

// The client went away: not a storage failure, so not ErrUnavailable.
func TestListPublished_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := problem.NewRepository(problemtest.NewFakeStore()).ListPublished(ctx, problem.PageRequest{Limit: 20})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}
}

func TestCreate_Validation(t *testing.T) {
	tests := []struct {
		name string
		in   problem.NewProblem
		msg  string
	}{
		{"empty title", problem.NewProblem{Title: "", Status: problem.StatusPublished}, "title"},
		{"title too long", problem.NewProblem{Title: strings.Repeat("я", problem.MaxTitleLength+1), Status: problem.StatusPublished}, "title"},
		{"empty status", problem.NewProblem{Title: "T", Status: ""}, "status"},
		{"unknown status", problem.NewProblem{Title: "T", Status: "archived"}, "status"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &problemtest.StubStore{}
			got, err := problem.NewRepository(store).Create(context.Background(), tc.in)
			if !errors.Is(err, problem.ErrInvalidProblem) {
				t.Fatalf("err = %v, want ErrInvalidProblem", err)
			}
			if !strings.Contains(err.Error(), tc.msg) {
				t.Fatalf("err = %q, want it to mention %q", err, tc.msg)
			}
			if got != (problem.Problem{}) {
				t.Fatalf("got %+v on failure, want zero Problem", got)
			}
			if store.InsertCalls() != 0 {
				t.Fatal("store called for invalid input")
			}
		})
	}
}

// The limit counts characters, not bytes: 120 Cyrillic letters are valid.
func TestCreate_TitleAtMaxLength(t *testing.T) {
	title := strings.Repeat("я", problem.MaxTitleLength)
	got, err := problem.NewRepository(problemtest.NewFakeStore()).Create(context.Background(),
		problem.NewProblem{Title: title, Difficulty: 800, Status: problem.StatusDraft})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Title != title {
		t.Fatal("title not preserved")
	}
}

func TestCreate_StoreFailure(t *testing.T) {
	store := &problemtest.StubStore{InsertFn: func(context.Context, problem.NewProblem) (problem.Problem, error) {
		return problem.Problem{ID: "partial"}, problemtest.ErrStoreDown
	}}

	got, err := problem.NewRepository(store).Create(context.Background(),
		problem.NewProblem{Title: "T", Status: problem.StatusDraft})
	if !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("err = %v, want wrapping ErrStoreDown", err)
	}
	if got != (problem.Problem{}) {
		t.Fatalf("got %+v on failure, want zero Problem", got)
	}
}

func TestCreate_DeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := problem.NewRepository(problemtest.BlockingStore{}).Create(ctx,
		problem.NewProblem{Title: "T", Status: problem.StatusDraft})
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

func TestNewRepository_NilStorePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewRepository(nil) did not panic")
		}
	}()
	problem.NewRepository(nil)
}

func TestStatusValid(t *testing.T) {
	for s, want := range map[problem.Status]bool{
		problem.StatusDraft:     true,
		problem.StatusPublished: true,
		"":                      false,
		"PUBLISHED":             false,
	} {
		if got := s.Valid(); got != want {
			t.Errorf("Status(%q).Valid() = %v, want %v", s, got, want)
		}
	}
}
