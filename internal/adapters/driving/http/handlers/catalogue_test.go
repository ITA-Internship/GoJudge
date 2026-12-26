package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/handlers"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/pagetoken"
	"github.com/ITA-Internship/GoJudge/internal/application/catalogue"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem/problemtest"
)

// --- helpers -------------------------------------------------------------

type entry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Difficulty  int32  `json:"difficulty"`
	SolvedState string `json:"solved_state"`
}

type listBody struct {
	Problems      []entry `json:"problems"`
	NextPageToken string  `json:"next_page_token"`
}

type errBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func testCodec(t *testing.T) *pagetoken.Codec {
	t.Helper()
	c, err := pagetoken.New(bytes.Repeat([]byte{7}, pagetoken.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// newHandler returns a handler over an in-memory catalogue seeded with
// problems, and the buffer its logger writes to.
func newHandler(t *testing.T, seeds ...problem.NewProblem) (http.Handler, *bytes.Buffer) {
	t.Helper()
	repo := problemtest.NewFakeRepository()
	svc := catalogue.NewService(repo)
	for _, s := range seeds {
		if _, err := svc.Create(context.Background(), s); err != nil {
			t.Fatalf("seed %q: %v", s.Title, err)
		}
	}
	return newHandlerWith(t, svc)
}

func newHandlerWith(t *testing.T, lister handlers.CatalogueLister) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return handlers.NewCatalogueHandler(lister, testCodec(t), logger), &logs
}

func pub(title string, difficulty int32) problem.NewProblem {
	return problem.NewProblem{Title: title, Difficulty: difficulty, Status: problem.StatusPublished}
}

func draft(title string, difficulty int32) problem.NewProblem {
	return problem.NewProblem{Title: title, Difficulty: difficulty, Status: problem.StatusDraft}
}

// manyPublished returns n published problems "P001", "P002", ... with one
// difficulty, so the FR-08 order is the title order.
func manyPublished(n int) []problem.NewProblem {
	out := make([]problem.NewProblem, n)
	for i := range out {
		out[i] = pub(fmt.Sprintf("P%03d", i+1), 800)
	}
	return out
}

func get(t *testing.T, h http.Handler, params url.Values, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	target := handlers.CataloguePath
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeList(t *testing.T, rec *httptest.ResponseRecorder) listBody {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	var body listBody
	dec := json.NewDecoder(rec.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Problems == nil {
		t.Fatal(`body has no "problems" array`)
	}
	return body
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) errBody {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, status, rec.Body)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store on an error", got)
	}
	if rec.Header().Get("ETag") != "" {
		t.Fatal("an error response has an ETag")
	}
	raw := rec.Body.Bytes()
	if bytes.Contains(raw, []byte(`"problems"`)) {
		t.Fatalf("error response contains a list: %s", raw)
	}
	var body errBody
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		t.Fatalf("decode error body %s: %v", raw, err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("error = %+v, want code %q and a message", body.Error, code)
	}
	return body
}

func titles(es []entry) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, e.Title)
	}
	return out
}

func q(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

// --- content and access --------------------------------------------------

// SPEC-F02 AC-01, AC-02, AC-03, AC-07, AC-08.
func TestCatalogue_EntriesArePublishedOnlyWithExactFields(t *testing.T) {
	h, _ := newHandler(t, pub("Two Sum", 800), draft("Secret Draft", 800), pub("Binary Search", 1000))

	for _, header := range []http.Header{nil, {"Authorization": {"Bearer anything"}}} {
		rec := get(t, h, nil, header)
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("Content-Type = %q", ct)
		}
		raw := rec.Body.String()
		body := decodeList(t, rec) // DisallowUnknownFields: exactly the FR-03 fields

		if got, want := titles(body.Problems), []string{"Two Sum", "Binary Search"}; !slices.Equal(got, want) {
			t.Fatalf("titles = %v, want %v", got, want)
		}
		for _, e := range body.Problems {
			if e.ID == "" || e.SolvedState != "unknown" {
				t.Fatalf("entry %+v: want an id and solved_state unknown", e)
			}
		}
		if strings.Contains(raw, "Secret Draft") {
			t.Fatal("the response mentions a draft")
		}
		if body.NextPageToken != "" {
			t.Fatalf("next_page_token = %q on the only page, want empty", body.NextPageToken)
		}
	}
}

// difficulty is a JSON number, not a string (AC-02).
func TestCatalogue_DifficultyIsAnInteger(t *testing.T) {
	h, _ := newHandler(t, pub("Two Sum", 800))
	rec := get(t, h, nil, nil)
	if !strings.Contains(rec.Body.String(), `"difficulty":800`) {
		t.Fatalf("body %s: want difficulty as the number 800", rec.Body)
	}
}

// SPEC-F02 AC-05, FR-12.
func TestCatalogue_Empty(t *testing.T) {
	for name, seeds := range map[string][]problem.NewProblem{
		"no problems": nil,
		"only drafts": {draft("Draft", 800)},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := newHandler(t, seeds...)
			rec := get(t, h, nil, nil)
			if got := rec.Body.String(); got != `{"problems":[],"next_page_token":""}`+"\n" {
				t.Fatalf("body = %q, want an empty list and an empty token", got)
			}
		})
	}
}

// --- pagination ----------------------------------------------------------

// SPEC-F02 AC-09: pages of 10, 10 and 5, each problem once, FR-08 order.
func TestCatalogue_Pages(t *testing.T) {
	h, _ := newHandler(t, manyPublished(25)...)

	var all []string
	var sizes []int
	token := ""
	for range 5 {
		params := q("page_size", "10")
		if token != "" {
			params.Set("page_token", token)
		}
		body := decodeList(t, get(t, h, params, nil))
		sizes = append(sizes, len(body.Problems))
		all = append(all, titles(body.Problems)...)
		token = body.NextPageToken
		if token == "" {
			break
		}
	}
	if !slices.Equal(sizes, []int{10, 10, 5}) {
		t.Fatalf("page sizes = %v, want [10 10 5]", sizes)
	}
	want := titles(entriesFor(manyPublished(25)))
	if !slices.Equal(all, want) {
		t.Fatalf("titles = %v, want %v", all, want)
	}
}

func entriesFor(ps []problem.NewProblem) []entry {
	out := make([]entry, 0, len(ps))
	for _, p := range ps {
		out = append(out, entry{Title: p.Title})
	}
	return out
}

// SPEC-F02 AC-10, FR-09, FR-10: page_size rules.
func TestCatalogue_PageSize(t *testing.T) {
	h, _ := newHandler(t, manyPublished(101)...)

	accepted := []struct {
		raw  string
		want int
	}{
		{"", 20},
		{"0", 20},
		{"1", 1},
		{"+5", 5},
		{"100", 100},
		{"101", 100},
		{"500", 100},
		{"99999999999999999999", 100},
	}
	for _, tc := range accepted {
		t.Run("accept "+tc.raw, func(t *testing.T) {
			params := url.Values{}
			if tc.raw != "" {
				params.Set("page_size", tc.raw)
			}
			if got := len(decodeList(t, get(t, h, params, nil)).Problems); got != tc.want {
				t.Fatalf("page_size=%q gave %d entries, want %d", tc.raw, got, tc.want)
			}
		})
	}

	for _, raw := range []string{"-1", "abc", "1.5", "1e2", " 5", "0x10", "-99999999999999999999"} {
		t.Run("reject "+raw, func(t *testing.T) {
			body := assertError(t, get(t, h, q("page_size", raw), nil), http.StatusBadRequest, "validation_error")
			if body.Error.Message != "Invalid query parameter: page_size." {
				t.Fatalf("message = %q", body.Error.Message)
			}
		})
	}
}

// SPEC-F02 AC-10, FR-10: page_token rules.
func TestCatalogue_PageToken(t *testing.T) {
	h, _ := newHandler(t, append(manyPublished(30), pub("Sum A", 900), pub("Sum B", 900), pub("Sum C", 900))...)

	first := decodeList(t, get(t, h, q("page_size", "10"), nil))
	if first.NextPageToken == "" {
		t.Fatal("first page has no next_page_token")
	}
	searchFirst := decodeList(t, get(t, h, q("page_size", "1", "q", "sum"), nil))
	if searchFirst.NextPageToken == "" {
		t.Fatal("first search page has no next_page_token")
	}

	changed := []byte(first.NextPageToken)
	changed[len(changed)/2] ^= 0x01

	rejected := []struct {
		name   string
		params url.Values
	}{
		{"changed", q("page_token", string(changed))},
		{"made up", q("page_token", "abc")},
		{"other key", q("page_token", otherKeyToken(t))},
		{"list token used with a search", q("page_token", first.NextPageToken, "q", "sum")},
		{"search token used without a search", q("page_token", searchFirst.NextPageToken)},
		{"search token used with another search", q("page_token", searchFirst.NextPageToken, "q", "sum b")},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			body := assertError(t, get(t, h, tc.params, nil), http.StatusBadRequest, "validation_error")
			if body.Error.Message != "Invalid query parameter: page_token." {
				t.Fatalf("message = %q", body.Error.Message)
			}
		})
	}

	// The same search written differently is the same search (FR-11).
	t.Run("search token with an equivalent q", func(t *testing.T) {
		body := decodeList(t, get(t, h, q("page_size", "1", "q", "  SUM ", "page_token", searchFirst.NextPageToken), nil))
		if got := titles(body.Problems); !slices.Equal(got, []string{"Sum B"}) {
			t.Fatalf("titles = %v, want [Sum B]", got)
		}
	})

	// The page size may change between pages; the cursor does not depend on it.
	t.Run("another page size", func(t *testing.T) {
		body := decodeList(t, get(t, h, q("page_size", "5", "page_token", first.NextPageToken), nil))
		if got := titles(body.Problems); !slices.Equal(got, []string{"P011", "P012", "P013", "P014", "P015"}) {
			t.Fatalf("titles = %v", got)
		}
	})
}

func otherKeyToken(t *testing.T) string {
	t.Helper()
	other, err := pagetoken.New(bytes.Repeat([]byte{9}, pagetoken.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	h := handlers.NewCatalogueHandler(catalogue.NewService(seeded(t, manyPublished(3)...)), other, slog.New(slog.DiscardHandler))
	return decodeList(t, get(t, h, q("page_size", "1"), nil)).NextPageToken
}

func seeded(t *testing.T, seeds ...problem.NewProblem) *problemtest.FakeRepository {
	t.Helper()
	repo := problemtest.NewFakeRepository()
	for _, s := range seeds {
		if _, err := repo.Create(context.Background(), s); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// --- search --------------------------------------------------------------

// SPEC-F02 AC-11, AC-12, and AC-01 with a search.
func TestCatalogue_Search(t *testing.T) {
	h, _ := newHandler(t, pub("Two Sum", 800), pub("Sum of Digits", 900), pub("Binary Search", 1000), draft("Sum Draft", 800))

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
		{"draft", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.q, func(t *testing.T) {
			body := decodeList(t, get(t, h, q("q", tc.q), nil))
			if got := titles(body.Problems); !slices.Equal(got, tc.want) {
				t.Fatalf("q=%q: titles = %v, want %v", tc.q, got, tc.want)
			}
			if body.NextPageToken != "" {
				t.Fatalf("next_page_token = %q, want empty", body.NextPageToken)
			}
		})
	}

	for name, raw := range map[string]string{
		"101 characters": strings.Repeat("a", 101),
		"NUL":            "sum\x00",
	} {
		t.Run("reject "+name, func(t *testing.T) {
			body := assertError(t, get(t, h, q("q", raw), nil), http.StatusBadRequest, "validation_error")
			if body.Error.Message != "Invalid query parameter: q." {
				t.Fatalf("message = %q", body.Error.Message)
			}
		})
	}
}

// --- failures ------------------------------------------------------------

type stubLister struct {
	err error
}

func (s stubLister) ListPublished(context.Context, catalogue.PageRequest) (catalogue.Page, error) {
	return catalogue.Page{}, s.err
}

// SPEC-F02 AC-06, FR-13: unavailable storage is 503, any other error 500;
// never a list.
func TestCatalogue_Failures(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"unavailable", fmt.Errorf("wrapped: %w", problem.ErrUnavailable), http.StatusServiceUnavailable, "service_unavailable"},
		{"cancelled", context.Canceled, http.StatusServiceUnavailable, "service_unavailable"},
		{"unexpected", errors.New("relation \"problems\" does not exist"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, logs := newHandlerWith(t, stubLister{err: tc.err})
			rec := get(t, h, nil, nil)
			body := assertError(t, rec, tc.status, tc.code)
			if strings.Contains(body.Error.Message, "relation") {
				t.Fatalf("message %q leaks the internal error", body.Error.Message)
			}
			var line struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil || line.Error != tc.err.Error() {
				t.Fatalf("log %s: want one line with the error %q", logs, tc.err)
			}
		})
	}
}

// SPEC-F02 AC-06, NFR-05: a repository call longer than the 2-second
// deadline is 503.
func TestCatalogue_Deadline(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the 2-second repository deadline")
	}
	h, _ := newHandlerWith(t, catalogue.NewService(problemtest.BlockingRepository{}))
	assertError(t, get(t, h, nil, nil), http.StatusServiceUnavailable, "service_unavailable")
}

// docs/architecture/logging.md: query strings, and so q and page tokens,
// are never logged.
func TestCatalogue_LogsHoldNoQuery(t *testing.T) {
	h, logs := newHandlerWith(t, stubLister{err: errors.New("boom")})
	get(t, h, q("q", "secret words", "page_size", "3"), nil)
	if strings.Contains(logs.String(), "secret") || strings.Contains(logs.String(), "page_size") {
		t.Fatalf("log contains the query: %s", logs)
	}
}

// --- caching headers -----------------------------------------------------

// SPEC-F02 AC-13, FR-14.
func TestCatalogue_ETag(t *testing.T) {
	h, _ := newHandler(t, manyPublished(25)...)

	first := get(t, h, nil, nil)
	etag := first.Header().Get("ETag")
	if got := first.Header().Get("Cache-Control"); got != "public, max-age=30" {
		t.Fatalf("Cache-Control = %q, want public, max-age=30", got)
	}
	if !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) || len(etag) < 3 {
		t.Fatalf("ETag = %q, want a quoted strong entity tag", etag)
	}
	if decodeList(t, first).NextPageToken == "" {
		t.Fatal("test needs a page with a next_page_token")
	}

	// The same page again has the same ETag, also with its next page token.
	if again := get(t, h, nil, nil).Header().Get("ETag"); again != etag {
		t.Fatalf("second ETag = %q, want %q", again, etag)
	}

	for _, inm := range []string{etag, "W/" + etag, `"other", ` + etag, "*"} {
		t.Run("If-None-Match "+inm, func(t *testing.T) {
			rec := get(t, h, nil, http.Header{"If-None-Match": {inm}})
			if rec.Code != http.StatusNotModified {
				t.Fatalf("status = %d, want 304", rec.Code)
			}
			if rec.Body.Len() != 0 {
				t.Fatalf("304 has a body: %q", rec.Body)
			}
			if rec.Header().Get("ETag") != etag || rec.Header().Get("Cache-Control") != "public, max-age=30" {
				t.Fatalf("304 headers = %v", rec.Header())
			}
		})
	}

	t.Run("stale If-None-Match", func(t *testing.T) {
		rec := get(t, h, nil, http.Header{"If-None-Match": {`"stale"`}})
		decodeList(t, rec)
	})

	t.Run("another page has another ETag", func(t *testing.T) {
		if other := get(t, h, q("page_size", "5"), nil).Header().Get("ETag"); other == etag {
			t.Fatal("a different page has the same ETag")
		}
	})
}
