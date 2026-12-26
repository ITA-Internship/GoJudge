package problemtest

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/google/uuid"
)

// RunRepositoryContract runs the problem.Repository contract (SPEC-F02
// FR-01, FR-02, FR-08, FR-09, FR-11, FR-12) against an implementation. It runs
// against FakeRepository in unit tests and against the PostgreSQL adapter
// in integration tests, so both behave the same and FakeRepository stays a
// faithful double.
//
// newRepo must return a repository over empty problem storage on each call.
//
// Collation note: FR-08 orders by title. PostgreSQL orders text by the
// column collation, FakeRepository by bytes. The fixtures use titles whose
// order is the same in both (one capitalised ASCII word, or a capital
// letter with zero-padded digits).
func RunRepositoryContract(t *testing.T, newRepo func(t *testing.T) problem.Repository) {
	t.Helper()

	// S3-08 AC-01: a created problem is stored with a generated ID.
	t.Run("CreateStoresProblem", func(t *testing.T) {
		repo := newRepo(t)
		in := problem.NewProblem{Title: "Alpha", Difficulty: 800, Status: problem.StatusDraft}

		got, err := repo.Create(context.Background(), in)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if got.ID == uuid.Nil {
			t.Fatal("stored problem has a nil ID")
		}
		want := problem.Problem{ID: got.ID, Title: in.Title, Difficulty: in.Difficulty, Status: in.Status}
		if got != want {
			t.Fatalf("Create = %+v, want %+v", got, want)
		}

		other := mustCreate(t, repo, "Alpha", 800, problem.StatusDraft)
		if other.ID == got.ID {
			t.Fatal("two problems got the same ID")
		}
	})

	// SPEC-F02 AC-01, FR-01, FR-02.
	t.Run("PublishedOnly", func(t *testing.T) {
		repo := newRepo(t)
		published := mustCreate(t, repo, "Published", 900, problem.StatusPublished)
		mustCreate(t, repo, "Draft", 800, problem.StatusDraft)

		got := mustList(t, repo, nil, 100)
		want := []problem.Summary{{ID: published.ID, Title: "Published", Difficulty: 900}}
		if !slices.Equal(got, want) {
			t.Fatalf("ListPublished = %+v, want %+v", got, want)
		}
	})

	// FR-12: only drafts is an empty catalogue.
	t.Run("OnlyDrafts", func(t *testing.T) {
		repo := newRepo(t)
		mustCreate(t, repo, "Draft", 800, problem.StatusDraft)
		assertEmpty(t, mustList(t, repo, nil, 100))
	})

	// SPEC-F02 AC-05, FR-12.
	t.Run("Empty", func(t *testing.T) {
		assertEmpty(t, mustList(t, newRepo(t), nil, 100))
	})

	// FR-08: difficulty, then title, then ID; duplicate titles are allowed.
	t.Run("Order", func(t *testing.T) {
		repo := newRepo(t)
		delta := mustCreate(t, repo, "Delta", 900, problem.StatusPublished)
		alpha := mustCreate(t, repo, "Alpha", 900, problem.StatusPublished)
		echo1 := mustCreate(t, repo, "Echo", 800, problem.StatusPublished)
		bravo := mustCreate(t, repo, "Bravo", 1000, problem.StatusPublished)
		charlie := mustCreate(t, repo, "Charlie", 800, problem.StatusPublished)
		echo2 := mustCreate(t, repo, "Echo", 800, problem.StatusPublished)
		mustCreate(t, repo, "Aardvark", 800, problem.StatusDraft)

		echoes := []uuid.UUID{echo1.ID, echo2.ID}
		slices.SortFunc(echoes, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
		want := []uuid.UUID{charlie.ID, echoes[0], echoes[1], alpha.ID, delta.ID, bravo.ID}

		if got := ids(mustList(t, repo, nil, 100)); !slices.Equal(got, want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
	})

	t.Run("Limit", func(t *testing.T) {
		repo := newRepo(t)
		for i := 1; i <= 5; i++ {
			mustCreate(t, repo, fmt.Sprintf("P%02d", i), 800, problem.StatusPublished)
		}
		got := mustList(t, repo, nil, 3)
		if titles := titlesOf(got); !slices.Equal(titles, []string{"P01", "P02", "P03"}) {
			t.Fatalf("titles = %v, want the first 3", titles)
		}
	})

	// FR-09: the list starts strictly after the cursor, on every key.
	t.Run("AfterCursor", func(t *testing.T) {
		repo := newRepo(t)
		a := mustCreate(t, repo, "Alpha", 800, problem.StatusPublished)
		mustCreate(t, repo, "Bravo", 800, problem.StatusPublished)
		mustCreate(t, repo, "Alpha", 900, problem.StatusPublished)
		mustCreate(t, repo, "Charlie", 900, problem.StatusDraft)

		tests := []struct {
			name  string
			after problem.Cursor
			want  []string
		}{
			{"before all", problem.Cursor{Difficulty: 700}, []string{"Alpha", "Bravo", "Alpha"}},
			{"at a row", problem.Cursor{Difficulty: 800, Title: "Alpha", ID: a.ID}, []string{"Bravo", "Alpha"}},
			{"between titles", problem.Cursor{Difficulty: 800, Title: "Azure"}, []string{"Bravo", "Alpha"}},
			{"next difficulty", problem.Cursor{Difficulty: 850}, []string{"Alpha"}},
			{"after all", problem.Cursor{Difficulty: 3500, Title: "Zulu"}, []string{}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got := mustList(t, repo, &tc.after, 100)
				if got == nil {
					t.Fatal("ListPublished returned nil, want a non-nil slice")
				}
				if titles := titlesOf(got); !slices.Equal(titles, tc.want) {
					t.Fatalf("titles = %v, want %v", titles, tc.want)
				}
			})
		}
	})

	// FR-09: the keyset cursor survives duplicate titles at a page boundary.
	t.Run("PagesWithDuplicateTitles", func(t *testing.T) {
		repo := newRepo(t)
		for range 5 {
			mustCreate(t, repo, "Same", 800, problem.StatusPublished)
		}

		var all []problem.Summary
		var after *problem.Cursor
		for range 10 {
			page := mustList(t, repo, after, 2)
			if len(page) == 0 {
				break
			}
			all = append(all, page...)
			next := problem.CursorOf(page[len(page)-1])
			after = &next
		}
		if !slices.Equal(ids(all), ids(mustList(t, repo, nil, 100))) {
			t.Fatalf("paged list %v differs from the single list", ids(all))
		}
	})

	// SPEC-F02 FR-11, AC-11, AC-12 (F02-02): every word of the search is
	// the start of a word in the title, case-insensitive; punctuation only
	// separates words.
	t.Run("Search", func(t *testing.T) {
		repo := newRepo(t)
		mustCreate(t, repo, "Two Sum", 800, problem.StatusPublished)
		mustCreate(t, repo, "Sum of Digits", 900, problem.StatusPublished)
		mustCreate(t, repo, "Binary Search", 1000, problem.StatusPublished)
		mustCreate(t, repo, "Checksum", 800, problem.StatusPublished)
		mustCreate(t, repo, "Range-Sum Query", 1200, problem.StatusPublished)
		mustCreate(t, repo, "Summary Draft", 800, problem.StatusDraft)

		tests := []struct {
			q    string
			want []string
		}{
			{"sum", []string{"Two Sum", "Sum of Digits", "Range-Sum Query"}},
			{"SU", []string{"Two Sum", "Sum of Digits", "Range-Sum Query"}},
			{"two su", []string{"Two Sum"}},
			{"sum & !*", []string{"Two Sum", "Sum of Digits", "Range-Sum Query"}},
			{"range", []string{"Range-Sum Query"}},
			{"digits sum", []string{"Sum of Digits"}},
			{"um", []string{}},
			{"xyz", []string{}},
		}
		for _, tc := range tests {
			t.Run(tc.q, func(t *testing.T) {
				got := mustSearch(t, repo, tc.q, nil, 100)
				if got == nil {
					t.Fatal("SearchPublished returned nil, want a non-nil slice")
				}
				if titles := titlesOf(got); !slices.Equal(titles, tc.want) {
					t.Fatalf("titles = %v, want %v", titles, tc.want)
				}
			})
		}
	})

	// FR-08, FR-09 with FR-11: search results keep the catalogue order and
	// page with the same keyset cursor.
	t.Run("SearchPages", func(t *testing.T) {
		repo := newRepo(t)
		for i := 1; i <= 5; i++ {
			mustCreate(t, repo, fmt.Sprintf("Sum P%02d", i), 800, problem.StatusPublished)
			mustCreate(t, repo, fmt.Sprintf("Other P%02d", i), 800, problem.StatusPublished)
		}

		var all []problem.Summary
		var after *problem.Cursor
		for range 10 {
			page := mustSearch(t, repo, "sum", after, 2)
			if len(page) == 0 {
				break
			}
			all = append(all, page...)
			next := problem.CursorOf(page[len(page)-1])
			after = &next
		}
		want := []string{"Sum P01", "Sum P02", "Sum P03", "Sum P04", "Sum P05"}
		if titles := titlesOf(all); !slices.Equal(titles, want) {
			t.Fatalf("paged search = %v, want %v", titles, want)
		}
	})
}

func mustSearch(t *testing.T, repo problem.Repository, q string, after *problem.Cursor, limit int32) []problem.Summary {
	t.Helper()
	search, err := problem.ParseTitleSearch(q)
	if err != nil {
		t.Fatalf("ParseTitleSearch(%q): %v", q, err)
	}
	got, err := repo.SearchPublished(context.Background(), search, after, limit)
	if err != nil {
		t.Fatalf("SearchPublished(%q): %v", q, err)
	}
	return got
}

func mustCreate(t *testing.T, repo problem.Repository, title string, difficulty int32, status problem.Status) problem.Problem {
	t.Helper()
	p, err := repo.Create(context.Background(), problem.NewProblem{Title: title, Difficulty: difficulty, Status: status})
	if err != nil {
		t.Fatalf("Create %q: %v", title, err)
	}
	return p
}

func mustList(t *testing.T, repo problem.Repository, after *problem.Cursor, limit int32) []problem.Summary {
	t.Helper()
	got, err := repo.ListPublished(context.Background(), after, limit)
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	return got
}

func assertEmpty(t *testing.T, got []problem.Summary) {
	t.Helper()
	if got == nil || len(got) != 0 {
		t.Fatalf("ListPublished = %#v, want an empty non-nil slice", got)
	}
}

func ids(ps []problem.Summary) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.ID)
	}
	return out
}

func titlesOf(ps []problem.Summary) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Title)
	}
	return out
}
