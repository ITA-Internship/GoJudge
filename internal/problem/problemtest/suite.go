package problemtest

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/problem"
)

// RunStoreSuite runs the SPEC-F02 repository scenarios against a Store,
// through problem.Repository. The same suite runs against FakeStore (unit
// tests) and against the PostgreSQL Store from INF-05 (integration tests),
// so both are held to the same behaviour and FakeStore stays a faithful
// double for F02-02 tests.
//
// newStore must return a Store over an empty problem storage on each call.
//
// Collation note: FR-08 orders by title. PostgreSQL orders text by the
// column's collation, FakeStore by bytes. The fixtures use titles whose
// order is the same in both (one capitalised ASCII word, or "P" with
// zero-padded digits), so the suite does not depend on the collation.
func RunStoreSuite(t *testing.T, newStore func(t *testing.T) problem.Store) {
	t.Helper()

	t.Run("PersistAndList", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))

		stored := mustCreate(t, repo, "Alpha", 800, problem.StatusPublished)
		if stored.ID == "" {
			t.Fatal("stored problem has an empty ID")
		}
		if stored.Title != "Alpha" || stored.Difficulty != 800 || stored.Status != problem.StatusPublished {
			t.Fatalf("stored problem = %+v, fields not preserved", stored)
		}

		page := mustList(t, repo, nil, problem.DefaultPageSize)
		want := []problem.Summary{{ID: stored.ID, Title: "Alpha", Difficulty: 800}}
		if !slices.Equal(page.Problems, want) || page.Next != nil {
			t.Fatalf("page = %+v (next %v), want %+v and no next", page.Problems, page.Next, want)
		}
	})

	// SPEC-F02 AC-01, FR-01, FR-02.
	t.Run("PublishedOnly", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		p1 := mustCreate(t, repo, "Published", 800, problem.StatusPublished)
		mustCreate(t, repo, "Draft", 800, problem.StatusDraft)

		page := mustList(t, repo, nil, problem.DefaultPageSize)
		if got := ids(page.Problems); !slices.Equal(got, []string{p1.ID}) {
			t.Fatalf("ids = %v, want only %s", got, p1.ID)
		}
	})

	// FR-12: only drafts is an empty catalogue for learners.
	t.Run("OnlyDrafts", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		mustCreate(t, repo, "Draft", 800, problem.StatusDraft)
		assertEmpty(t, mustList(t, repo, nil, problem.DefaultPageSize))
	})

	// SPEC-F02 AC-05, FR-12.
	t.Run("Empty", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		assertEmpty(t, mustList(t, repo, nil, problem.DefaultPageSize))
	})

	// FR-08: difficulty, then title, then ID; duplicate titles allowed.
	t.Run("Order", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		delta := mustCreate(t, repo, "Delta", 900, problem.StatusPublished)
		alpha := mustCreate(t, repo, "Alpha", 900, problem.StatusPublished)
		echo1 := mustCreate(t, repo, "Echo", 800, problem.StatusPublished)
		bravo := mustCreate(t, repo, "Bravo", 1000, problem.StatusPublished)
		charlie := mustCreate(t, repo, "Charlie", 800, problem.StatusPublished)
		echo2 := mustCreate(t, repo, "Echo", 800, problem.StatusPublished)
		mustCreate(t, repo, "Aardvark", 700, problem.StatusDraft)

		echoIDs := []string{echo1.ID, echo2.ID}
		slices.Sort(echoIDs)
		want := []string{charlie.ID, echoIDs[0], echoIDs[1], alpha.ID, delta.ID, bravo.ID}

		page := mustList(t, repo, nil, problem.DefaultPageSize)
		if got := ids(page.Problems); !slices.Equal(got, want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
	})

	// SPEC-F02 AC-09, FR-09: 25 published problems, pages of 10.
	t.Run("Pages", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		for i := 1; i <= 25; i++ {
			mustCreate(t, repo, fmt.Sprintf("P%02d", i), 800+(i%3)*100, problem.StatusPublished)
			if i%5 == 0 {
				mustCreate(t, repo, fmt.Sprintf("D%02d", i), 800, problem.StatusDraft)
			}
		}

		sizes, all := listAllPages(t, repo, 10)
		if !slices.Equal(sizes, []int{10, 10, 5}) {
			t.Fatalf("page sizes = %v, want [10 10 5]", sizes)
		}
		assertUnique(t, all)

		whole := mustList(t, repo, nil, problem.MaxPageSize)
		if !slices.Equal(ids(all), ids(whole.Problems)) {
			t.Fatalf("paged order %v differs from single-page order %v", ids(all), ids(whole.Problems))
		}
		for i := 1; i < len(all); i++ {
			if all[i].Difficulty < all[i-1].Difficulty {
				t.Fatalf("difficulty not ascending at %d: %+v", i, all)
			}
		}
	})

	// FR-09: a last page that is exactly full has no next cursor, so the
	// client never gets an empty extra page.
	t.Run("ExactlyFullLastPage", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		for i := 1; i <= 20; i++ {
			mustCreate(t, repo, fmt.Sprintf("P%02d", i), 800, problem.StatusPublished)
		}
		sizes, all := listAllPages(t, repo, 10)
		if !slices.Equal(sizes, []int{10, 10}) {
			t.Fatalf("page sizes = %v, want [10 10]", sizes)
		}
		assertUnique(t, all)
	})

	// The keyset cursor survives a duplicate title at a page boundary.
	t.Run("DuplicateTitlesAcrossPages", func(t *testing.T) {
		repo := problem.NewRepository(newStore(t))
		for range 5 {
			mustCreate(t, repo, "Same", 800, problem.StatusPublished)
		}
		sizes, all := listAllPages(t, repo, 2)
		if !slices.Equal(sizes, []int{2, 2, 1}) {
			t.Fatalf("page sizes = %v, want [2 2 1]", sizes)
		}
		assertUnique(t, all)
	})
}

func mustCreate(t *testing.T, repo *problem.Repository, title string, difficulty int, status problem.Status) problem.Problem {
	t.Helper()
	p, err := repo.Create(context.Background(), problem.NewProblem{Title: title, Difficulty: difficulty, Status: status})
	if err != nil {
		t.Fatalf("Create %q: %v", title, err)
	}
	return p
}

func mustList(t *testing.T, repo *problem.Repository, after *problem.Cursor, limit int) problem.Page {
	t.Helper()
	page, err := repo.ListPublished(context.Background(), problem.PageRequest{After: after, Limit: limit})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	return page
}

// listAllPages follows Next until the last page and returns each page size
// and all entries in order. It stops after 1000 pages to avoid a loop.
func listAllPages(t *testing.T, repo *problem.Repository, limit int) ([]int, []problem.Summary) {
	t.Helper()
	var (
		sizes []int
		all   []problem.Summary
		after *problem.Cursor
	)
	for range 1000 {
		page := mustList(t, repo, after, limit)
		sizes = append(sizes, len(page.Problems))
		all = append(all, page.Problems...)
		if page.Next == nil {
			return sizes, all
		}
		after = page.Next
	}
	t.Fatal("pagination did not end after 1000 pages")
	return nil, nil
}

func assertEmpty(t *testing.T, page problem.Page) {
	t.Helper()
	if page.Problems == nil || len(page.Problems) != 0 || page.Next != nil {
		t.Fatalf("page = %#v, want empty non-nil list and no next", page)
	}
}

func assertUnique(t *testing.T, all []problem.Summary) {
	t.Helper()
	seen := make(map[string]bool, len(all))
	for _, s := range all {
		if seen[s.ID] {
			t.Fatalf("problem %s listed twice", s.ID)
		}
		seen[s.ID] = true
	}
}

func ids(ps []problem.Summary) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.ID)
	}
	return out
}
