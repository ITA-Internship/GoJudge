//go:build integration

// PostgreSQL integration tests for F02-02, the catalogue list endpoint
// (S4-06; SPEC-F02 §10: AC-01, AC-02, AC-05, AC-06, AC-09, AC-11 at the
// integration level). The whole read path runs for real: HTTP handler,
// catalogue service, PostgreSQL adapter and the migrated schema.
//
// Run: TEST_DATABASE_URL=postgres://.../gojudge_test go test -race -tags=integration ./internal/adapters/driven/postgres/...
package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/handlers"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/pagetoken"
	"github.com/ITA-Internship/GoJudge/internal/application/catalogue"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

type catalogueEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Difficulty  int32  `json:"difficulty"`
	SolvedState string `json:"solved_state"`
}

type catalogueBody struct {
	Problems      []catalogueEntry `json:"problems"`
	NextPageToken string           `json:"next_page_token"`
}

func newCatalogueEndpoint(t *testing.T, repo *postgres.ProblemRepository) http.Handler {
	t.Helper()
	codec, err := pagetoken.New(bytes.Repeat([]byte{3}, pagetoken.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	return handlers.NewCatalogueHandler(catalogue.NewService(repo), codec, slog.New(slog.DiscardHandler))
}

func seedProblem(t *testing.T, repo *postgres.ProblemRepository, title string, difficulty int32, status problem.Status) problem.Problem {
	t.Helper()
	p, err := repo.Create(context.Background(), problem.NewProblem{Title: title, Difficulty: difficulty, Status: status})
	if err != nil {
		t.Fatalf("seed %q: %v", title, err)
	}
	return p
}

func getCatalogue(t *testing.T, h http.Handler, params url.Values) *httptest.ResponseRecorder {
	t.Helper()
	target := handlers.CataloguePath
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func decodeCatalogue(t *testing.T, rec *httptest.ResponseRecorder) catalogueBody {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	var body catalogueBody
	dec := json.NewDecoder(rec.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body
}

func entryTitles(es []catalogueEntry) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, e.Title)
	}
	return out
}

// SPEC-F02 AC-01, AC-02, AC-03 with and without a search: drafts are never
// listed, and each entry has exactly the FR-03 fields.
func TestCatalogueEndpoint_PublishedOnly(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	published := seedProblem(t, repo, "Two Sum", 800, problem.StatusPublished)
	seedProblem(t, repo, "Two Sum Draft", 800, problem.StatusDraft)
	h := newCatalogueEndpoint(t, repo)

	for _, params := range []url.Values{nil, {"q": {"two sum"}}} {
		body := decodeCatalogue(t, getCatalogue(t, h, params))
		want := []catalogueEntry{{ID: published.ID.String(), Title: "Two Sum", Difficulty: 800, SolvedState: "unknown"}}
		if !slices.Equal(body.Problems, want) {
			t.Fatalf("params %v: problems = %+v, want %+v", params, body.Problems, want)
		}
	}
}

// SPEC-F02 AC-05.
func TestCatalogueEndpoint_Empty(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	rec := getCatalogue(t, newCatalogueEndpoint(t, repo), nil)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"problems":[],"next_page_token":""}`+"\n" {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body)
	}
}

// SPEC-F02 AC-09 on PostgreSQL: 25 problems over several difficulties and a
// duplicate title give pages of 10, 10 and 5 in the FR-08 order, each once.
func TestCatalogueEndpoint_Pages(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	for i := 1; i <= 24; i++ {
		seedProblem(t, repo, fmt.Sprintf("P%02d", i), int32(800+100*(i%3)), problem.StatusPublished)
	}
	seedProblem(t, repo, "P01", 900, problem.StatusPublished) // duplicate title
	seedProblem(t, repo, "P99", 800, problem.StatusDraft)
	h := newCatalogueEndpoint(t, repo)

	var got []catalogueEntry
	var sizes []int
	token := ""
	for range 5 {
		params := url.Values{"page_size": {"10"}}
		if token != "" {
			params.Set("page_token", token)
		}
		body := decodeCatalogue(t, getCatalogue(t, h, params))
		sizes = append(sizes, len(body.Problems))
		got = append(got, body.Problems...)
		if token = body.NextPageToken; token == "" {
			break
		}
	}
	if !slices.Equal(sizes, []int{10, 10, 5}) {
		t.Fatalf("page sizes = %v, want [10 10 5]", sizes)
	}

	all := decodeCatalogue(t, getCatalogue(t, h, url.Values{"page_size": {"100"}})).Problems
	if !slices.Equal(got, all) {
		t.Fatalf("paged entries differ from the single page:\n%v\n%v", got, all)
	}
	if !slices.IsSortedFunc(all, func(a, b catalogueEntry) int {
		if a.Difficulty != b.Difficulty {
			return int(a.Difficulty - b.Difficulty)
		}
		if a.Title != b.Title {
			if a.Title < b.Title {
				return -1
			}
			return 1
		}
		return 0
	}) {
		t.Fatalf("entries are not in the difficulty, title order: %v", entryTitles(all))
	}
}

// SPEC-F02 AC-11, AC-12 on PostgreSQL full-text search, with paging.
func TestCatalogueEndpoint_Search(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	seedProblem(t, repo, "Two Sum", 800, problem.StatusPublished)
	seedProblem(t, repo, "Sum of Digits", 900, problem.StatusPublished)
	seedProblem(t, repo, "Binary Search", 1000, problem.StatusPublished)
	h := newCatalogueEndpoint(t, repo)

	tests := []struct {
		q    string
		want []string
	}{
		{"sum", []string{"Two Sum", "Sum of Digits"}},
		{"SU", []string{"Two Sum", "Sum of Digits"}},
		{"two su", []string{"Two Sum"}},
		{"   ", []string{"Two Sum", "Sum of Digits", "Binary Search"}},
		{"xyz", []string{}},
		{"sum & !*", []string{"Two Sum", "Sum of Digits"}},
		{"sum:* | binary", []string{}}, // no operator is interpreted
	}
	for _, tc := range tests {
		t.Run(tc.q, func(t *testing.T) {
			body := decodeCatalogue(t, getCatalogue(t, h, url.Values{"q": {tc.q}}))
			if got := entryTitles(body.Problems); !slices.Equal(got, tc.want) {
				t.Fatalf("q=%q: titles = %v, want %v", tc.q, got, tc.want)
			}
		})
	}

	t.Run("pages", func(t *testing.T) {
		first := decodeCatalogue(t, getCatalogue(t, h, url.Values{"q": {"sum"}, "page_size": {"1"}}))
		if got := entryTitles(first.Problems); !slices.Equal(got, []string{"Two Sum"}) || first.NextPageToken == "" {
			t.Fatalf("first page = %v, token %q", got, first.NextPageToken)
		}
		second := decodeCatalogue(t, getCatalogue(t, h, url.Values{"q": {"sum"}, "page_size": {"1"}, "page_token": {first.NextPageToken}}))
		if got := entryTitles(second.Problems); !slices.Equal(got, []string{"Sum of Digits"}) || second.NextPageToken != "" {
			t.Fatalf("second page = %v, token %q", got, second.NextPageToken)
		}
	})
}

// SPEC-F02 AC-06 on PostgreSQL: unreachable storage is 503 with no list.
func TestCatalogueEndpoint_StorageUnavailable(t *testing.T) {
	repo, pool := setupMigratedProblemsRepo(t)
	seedProblem(t, repo, "Two Sum", 800, problem.StatusPublished)
	h := newCatalogueEndpoint(t, repo)
	pool.Close()

	for _, params := range []url.Values{nil, {"q": {"sum"}}} {
		rec := getCatalogue(t, h, params)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("params %v: status = %d, want 503; body %s", params, rec.Code, rec.Body)
		}
		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Code != "service_unavailable" {
			t.Fatalf("body %s: want code service_unavailable", rec.Body)
		}
	}
}
