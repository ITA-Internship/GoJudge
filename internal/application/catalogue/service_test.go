package catalogue_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/application/catalogue"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem/problemtest"
	"github.com/google/uuid"
)

func listFn(rows []problem.Summary, err error) func(context.Context, *problem.Cursor, int32) ([]problem.Summary, error) {
	return func(context.Context, *problem.Cursor, int32) ([]problem.Summary, error) { return rows, err }
}

func newFakeService(t *testing.T, seeds ...problem.NewProblem) (*catalogue.Service, []problem.Problem) {
	t.Helper()
	svc := catalogue.NewService(problemtest.NewFakeRepository())
	stored := make([]problem.Problem, 0, len(seeds))
	for _, s := range seeds {
		p, err := svc.Create(context.Background(), s)
		if err != nil {
			t.Fatalf("seed %q: %v", s.Title, err)
		}
		stored = append(stored, p)
	}
	return svc, stored
}

func published(title string, difficulty int32) problem.NewProblem {
	return problem.NewProblem{Title: title, Difficulty: difficulty, Status: problem.StatusPublished}
}

func draft(title string, difficulty int32) problem.NewProblem {
	return problem.NewProblem{Title: title, Difficulty: difficulty, Status: problem.StatusDraft}
}

func assertZeroPage(t *testing.T, page catalogue.Page) {
	t.Helper()
	if page.Problems != nil || page.Next != nil {
		t.Fatalf("page = %+v on error, want zero Page", page)
	}
}

// S3-08 unit tests: published, unpublished and mixed datasets, empty result.
func TestListPublished_Datasets(t *testing.T) {
	tests := []struct {
		name  string
		seeds []problem.NewProblem
		want  []string
	}{
		{"published only", []problem.NewProblem{published("Bravo", 900), published("Alpha", 800)}, []string{"Alpha", "Bravo"}},
		{"unpublished only", []problem.NewProblem{draft("Alpha", 800), draft("Bravo", 900)}, []string{}},
		{"mixed", []problem.NewProblem{draft("Alpha", 800), published("Bravo", 900), draft("Charlie", 900), published("Delta", 800)}, []string{"Delta", "Bravo"}},
		{"empty", nil, []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newFakeService(t, tc.seeds...)

			page, err := svc.ListPublished(context.Background(), catalogue.PageRequest{Limit: catalogue.DefaultPageSize})
			if err != nil {
				t.Fatalf("ListPublished: %v", err)
			}
			if page.Problems == nil {
				t.Fatal("Problems is nil, want a non-nil slice (FR-12)")
			}
			titles := make([]string, 0, len(page.Problems))
			for _, p := range page.Problems {
				titles = append(titles, p.Title)
			}
			if !slices.Equal(titles, tc.want) || page.Next != nil {
				t.Fatalf("titles = %v (next %v), want %v and no next", titles, page.Next, tc.want)
			}
		})
	}
}

// SPEC-F02 AC-09: 25 published problems, pages of 10, 10 and 5.
func TestListPublished_Pages(t *testing.T) {
	var seeds []problem.NewProblem
	for i := range 25 {
		seeds = append(seeds, published(string(rune('A'+i)), 800+int32(i%3)*100))
		if i%5 == 0 {
			seeds = append(seeds, draft("Hidden", 800))
		}
	}
	svc, _ := newFakeService(t, seeds...)

	var sizes []int
	var all []problem.Summary
	req := catalogue.PageRequest{Limit: 10}
	for range 10 {
		page, err := svc.ListPublished(context.Background(), req)
		if err != nil {
			t.Fatalf("ListPublished: %v", err)
		}
		sizes = append(sizes, len(page.Problems))
		all = append(all, page.Problems...)
		if page.Next == nil {
			break
		}
		req.After = page.Next
	}
	if !slices.Equal(sizes, []int{10, 10, 5}) {
		t.Fatalf("page sizes = %v, want [10 10 5]", sizes)
	}
	whole, err := svc.ListPublished(context.Background(), catalogue.PageRequest{Limit: catalogue.MaxPageSize})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(all, whole.Problems) {
		t.Fatal("paged list differs from the single-page list")
	}
}

func TestListPublished_RejectsInvalidLimit(t *testing.T) {
	for _, limit := range []int{-1, 0, catalogue.MaxPageSize + 1} {
		repo := &problemtest.StubRepository{}

		page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: limit})
		if !errors.Is(err, catalogue.ErrInvalidPageRequest) {
			t.Fatalf("limit %d: err = %v, want ErrInvalidPageRequest", limit, err)
		}
		assertZeroPage(t, page)
		if repo.ListCalls() != 0 {
			t.Fatalf("limit %d: repository called for an invalid request", limit)
		}
	}
}

func TestListPublished_ReadsOneExtraRowAndPassesCursor(t *testing.T) {
	after := &problem.Cursor{Difficulty: 900, Title: "Alpha", ID: uuid.New()}
	var gotAfter *problem.Cursor
	var gotLimit int32
	repo := &problemtest.StubRepository{ListFn: func(_ context.Context, a *problem.Cursor, limit int32) ([]problem.Summary, error) {
		gotAfter, gotLimit = a, limit
		return nil, nil
	}}

	if _, err := catalogue.NewService(repo).ListPublished(context.Background(),
		catalogue.PageRequest{After: after, Limit: 10}); err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if gotLimit != 11 {
		t.Fatalf("repository limit = %d, want 11 (page size + 1)", gotLimit)
	}
	if gotAfter == nil || *gotAfter != *after {
		t.Fatalf("repository cursor = %v, want %v", gotAfter, after)
	}
}

func TestListPublished_NextCursorWhenMoreRows(t *testing.T) {
	rows := problemtest.Summaries(4)
	repo := &problemtest.StubRepository{ListFn: listFn(rows, nil)}

	page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 3})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(page.Problems, rows[:3]) {
		t.Fatalf("problems = %+v, want the first 3 rows", page.Problems)
	}
	if want := problem.CursorOf(rows[2]); page.Next == nil || *page.Next != want {
		t.Fatalf("next = %v, want the cursor of the last returned row %v", page.Next, want)
	}
}

// FR-09: a last page that is exactly full has no next cursor.
func TestListPublished_NoNextCursorOnExactlyFullLastPage(t *testing.T) {
	rows := problemtest.Summaries(3)
	repo := &problemtest.StubRepository{ListFn: listFn(rows, nil)}

	page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 3})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(page.Problems, rows) || page.Next != nil {
		t.Fatalf("page = %+v (next %v), want all rows and no next", page.Problems, page.Next)
	}
}

// FR-12: a nil answer from the repository is still an empty non-nil list.
func TestListPublished_EmptyIsNonNil(t *testing.T) {
	repo := &problemtest.StubRepository{ListFn: listFn(nil, nil)}

	page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if page.Problems == nil || len(page.Problems) != 0 || page.Next != nil {
		t.Fatalf("page = %#v, want an empty non-nil list and no next", page)
	}
}

// FR-13: an unexpected repository error is returned (500), not
// ErrUnavailable, and rows returned with the error are dropped.
func TestListPublished_UnexpectedError(t *testing.T) {
	repo := &problemtest.StubRepository{ListFn: listFn(problemtest.Summaries(2), problemtest.ErrStoreDown)}

	page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 20})
	if !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("err = %v, want wrapping ErrStoreDown", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}
	assertZeroPage(t, page)
}

// FR-13: a repository that reports unavailability keeps the mark (503).
func TestListPublished_RepositoryUnavailable(t *testing.T) {
	repo := &problemtest.StubRepository{ListFn: listFn(nil, errors.Join(problem.ErrUnavailable, problemtest.ErrStoreDown))}

	page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 20})
	if !errors.Is(err, problem.ErrUnavailable) || !errors.Is(err, problemtest.ErrStoreDown) {
		t.Fatalf("err = %v, want ErrUnavailable wrapping the repository error", err)
	}
	assertZeroPage(t, page)
}

// FR-13, SPEC-F02 AC-06: a call that exceeds the deadline is ErrUnavailable.
func TestListPublished_DeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	page, err := catalogue.NewService(problemtest.BlockingRepository{}).ListPublished(ctx, catalogue.PageRequest{Limit: 20})
	if !errors.Is(err, problem.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want ErrUnavailable and DeadlineExceeded", err)
	}
	assertZeroPage(t, page)
}

// NFR-05: the service bounds the repository call by QueryTimeout, even when
// the caller's context has no deadline.
func TestListPublished_AppliesQueryTimeout(t *testing.T) {
	var deadline time.Time
	var ok bool
	repo := &problemtest.StubRepository{ListFn: func(ctx context.Context, _ *problem.Cursor, _ int32) ([]problem.Summary, error) {
		deadline, ok = ctx.Deadline()
		return nil, nil
	}}

	before := time.Now()
	if _, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 20}); err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	after := time.Now()
	if !ok {
		t.Fatal("repository context has no deadline")
	}
	if deadline.Before(before.Add(catalogue.QueryTimeout)) || deadline.After(after.Add(catalogue.QueryTimeout)) {
		t.Fatalf("deadline %v is not QueryTimeout (%v) after the call", deadline, catalogue.QueryTimeout)
	}
}

// The caller went away: not a storage failure, so not ErrUnavailable.
func TestListPublished_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	page, err := catalogue.NewService(problemtest.NewFakeRepository()).ListPublished(ctx, catalogue.PageRequest{Limit: 20})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}
	assertZeroPage(t, page)
}

func TestCreate_PersistsValidProblem(t *testing.T) {
	svc, stored := newFakeService(t, draft("Two Sum", 800))

	got := stored[0]
	if got.ID == uuid.Nil || got.Title != "Two Sum" || got.Difficulty != 800 || got.Status != problem.StatusDraft {
		t.Fatalf("Create = %+v, fields not preserved", got)
	}
	page, err := svc.ListPublished(context.Background(), catalogue.PageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if len(page.Problems) != 0 {
		t.Fatalf("a draft is listed: %+v", page.Problems)
	}
}

func TestCreate_InvalidInputDoesNotCallRepository(t *testing.T) {
	repo := &problemtest.StubRepository{}

	got, err := catalogue.NewService(repo).Create(context.Background(), problem.NewProblem{Title: " ", Status: problem.StatusDraft})
	if !errors.Is(err, problem.ErrInvalidProblem) {
		t.Fatalf("err = %v, want ErrInvalidProblem", err)
	}
	if got != (problem.Problem{}) {
		t.Fatalf("got %+v on failure, want zero Problem", got)
	}
	if repo.CreateCalls() != 0 {
		t.Fatal("repository called for invalid input")
	}
}

func TestCreate_RepositoryFailure(t *testing.T) {
	repo := &problemtest.StubRepository{CreateFn: func(context.Context, problem.NewProblem) (problem.Problem, error) {
		return problem.Problem{ID: uuid.New()}, problemtest.ErrStoreDown
	}}

	got, err := catalogue.NewService(repo).Create(context.Background(), draft("T", 800))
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

	_, err := catalogue.NewService(problemtest.BlockingRepository{}).Create(ctx, draft("T", 800))
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

func TestNewService_NilRepositoryPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewService(nil) did not panic")
		}
	}()
	catalogue.NewService(nil)
}

// F02-02, SPEC-F02 FR-11: a title search goes to SearchPublished, no search
// to ListPublished, with the same look-ahead and cursor rules.
func TestListPublished_SearchRouting(t *testing.T) {
	rows := problemtest.Summaries(3)
	search, err := problem.ParseTitleSearch("p00")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("no search", func(t *testing.T) {
		repo := &problemtest.StubRepository{ListFn: listFn(rows, nil)}
		page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 2})
		if err != nil {
			t.Fatalf("ListPublished: %v", err)
		}
		if repo.ListCalls() != 1 || repo.SearchCalls() != 0 {
			t.Fatalf("calls: list=%d search=%d, want 1 and 0", repo.ListCalls(), repo.SearchCalls())
		}
		if len(page.Problems) != 2 || page.Next == nil {
			t.Fatalf("page = %+v, want 2 problems and a next cursor", page)
		}
	})

	t.Run("search", func(t *testing.T) {
		var gotSearch problem.TitleSearch
		var gotLimit int32
		repo := &problemtest.StubRepository{
			SearchFn: func(_ context.Context, s problem.TitleSearch, _ *problem.Cursor, limit int32) ([]problem.Summary, error) {
				gotSearch, gotLimit = s, limit
				return rows[:2], nil
			},
		}
		page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 2, Search: search})
		if err != nil {
			t.Fatalf("ListPublished: %v", err)
		}
		if repo.ListCalls() != 0 || repo.SearchCalls() != 1 {
			t.Fatalf("calls: list=%d search=%d, want 0 and 1", repo.ListCalls(), repo.SearchCalls())
		}
		if gotSearch.Key() != "p00" || gotLimit != 3 {
			t.Fatalf("SearchPublished got search %q, limit %d; want \"p00\", 3", gotSearch.Key(), gotLimit)
		}
		if len(page.Problems) != 2 || page.Next != nil {
			t.Fatalf("page = %+v, want 2 problems and no next cursor", page)
		}
	})

	t.Run("search error is classified", func(t *testing.T) {
		repo := &problemtest.StubRepository{
			SearchFn: func(context.Context, problem.TitleSearch, *problem.Cursor, int32) ([]problem.Summary, error) {
				return nil, context.DeadlineExceeded
			},
		}
		page, err := catalogue.NewService(repo).ListPublished(context.Background(), catalogue.PageRequest{Limit: 2, Search: search})
		if !errors.Is(err, problem.ErrUnavailable) {
			t.Fatalf("err = %v, want ErrUnavailable", err)
		}
		assertZeroPage(t, page)
	})
}

// SPEC-F02 AC-11 through the service and the in-memory repository.
func TestListPublished_SearchWithFake(t *testing.T) {
	svc, _ := newFakeService(t,
		published("Two Sum", 800), published("Sum of Digits", 900),
		published("Binary Search", 1000), draft("Sum Draft", 800))

	search, err := problem.ParseTitleSearch("  SUM ")
	if err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListPublished(context.Background(), catalogue.PageRequest{Limit: 10, Search: search})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	var titles []string
	for _, p := range page.Problems {
		titles = append(titles, p.Title)
	}
	if want := []string{"Two Sum", "Sum of Digits"}; !slices.Equal(titles, want) {
		t.Fatalf("titles = %v, want %v", titles, want)
	}
}
