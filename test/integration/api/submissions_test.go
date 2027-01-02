//go:build integration

package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const submissionSource = "package main // submission-marker"

// submissionResponse is the 202 body as a client sees it. It is declared here
// on purpose, so that renaming a JSON field in the handler fails the test.
type submissionResponse struct {
	ID        string  `json:"id"`
	ProblemID string  `json:"problem_id"`
	State     string  `json:"state"`
	Verdict   *string `json:"verdict"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// seedProblem stores a problem and returns its ID.
func seedProblem(t *testing.T, api testAPI, status string) string {
	t.Helper()
	var id string
	if err := api.pool.QueryRow(t.Context(),
		"INSERT INTO problems (title, difficulty, status) VALUES ('Two Sum', 800, $1) RETURNING id::text",
		status).Scan(&id); err != nil {
		t.Fatalf("seed problem: %v", err)
	}
	return id
}

// submit posts a submission and returns the status and the body. An empty
// token sends no Authorization header.
func submit(t *testing.T, api testAPI, token, problemID, source string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"source_code": source})
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		api.url+"/api/v1/problems/"+problemID+"/submissions", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST submission: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return res.StatusCode, string(raw)
}

func countSubmissions(t *testing.T, api testAPI) int {
	t.Helper()
	var n int
	if err := api.pool.QueryRow(t.Context(), "SELECT count(*) FROM submissions").Scan(&n); err != nil {
		t.Fatalf("count submissions: %v", err)
	}
	return n
}

// The submission is stored as QUEUED and belongs to the caller of the token.
func TestSubmissions_CreateStoresQueuedForCaller(t *testing.T) {
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", nil)
	callerID := getMe(t, api.url, token).ID
	problemID := seedProblem(t, api, "published")

	status, body := submit(t, api, token, problemID, submissionSource)
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want 202, body %s", status, body)
	}
	var got submissionResponse
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ProblemID != problemID || got.State != "QUEUED" || got.Verdict != nil ||
		got.CreatedAt == "" || got.UpdatedAt == "" {
		t.Errorf("unexpected response: %s", body)
	}

	var owner, source, state string
	if err := api.pool.QueryRow(t.Context(),
		"SELECT user_id::text, source_code, state FROM submissions WHERE id = $1", got.ID,
	).Scan(&owner, &source, &state); err != nil {
		t.Fatalf("read stored submission: %v", err)
	}
	if owner != callerID || source != submissionSource || state != "QUEUED" {
		t.Errorf("stored owner=%s source=%q state=%s, want owner %s", owner, source, state, callerID)
	}

	// The access log is written after the response; Close waits for it.
	api.server.Close()
	if strings.Contains(api.logs.String(), "submission-marker") {
		t.Error("logs contain source code")
	}
}

func TestSubmissions_RejectedRequestsStoreNothing(t *testing.T) {
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", nil)
	published := seedProblem(t, api, "published")
	draft := seedProblem(t, api, "draft")

	tests := []struct {
		name      string
		token     string
		problemID string
		source    string
		status    int
		code      string
	}{
		{"no token", "", published, submissionSource, 401, "unauthorized"},
		{"invalid token", "not-a-token", published, submissionSource, 401, "unauthorized"},
		{"draft problem", token, draft, submissionSource, 404, "not_found"},
		{"missing problem", token, uuid.NewString(), submissionSource, 404, "not_found"},
		{"problem ID is not a UUID", token, "two-sum", submissionSource, 400, "validation_error"},
		{"blank source", token, published, " \n\t", 400, "validation_error"},
		{"NUL in source", token, published, "package main\x00", 400, "validation_error"},
		{"source over 65536 bytes", token, published, strings.Repeat("x", 65537), 413, "payload_too_large"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, body := submit(t, api, tc.token, tc.problemID, tc.source)
			if status != tc.status || !strings.Contains(body, `"code":"`+tc.code+`"`) {
				t.Errorf("got %d %s, want %d %s", status, body, tc.status, tc.code)
			}
		})
	}
	if n := countSubmissions(t, api); n != 0 {
		t.Errorf("stored %d submissions, want 0", n)
	}
}

// One active submission per user and problem: another user is not blocked.
func TestSubmissions_SecondActiveIsConflict(t *testing.T) {
	api := newTestAPI(t)
	alice := api.idp.token(t, "auth0|alice", nil)
	bob := api.idp.token(t, "auth0|bob", nil)
	problemID := seedProblem(t, api, "published")

	if status, body := submit(t, api, alice, problemID, submissionSource); status != http.StatusAccepted {
		t.Fatalf("first submission: %d %s", status, body)
	}
	status, body := submit(t, api, alice, problemID, submissionSource)
	if status != http.StatusConflict || !strings.Contains(body, `"code":"submission_in_progress"`) {
		t.Errorf("second submission: got %d %s, want 409 submission_in_progress", status, body)
	}
	if status, body := submit(t, api, bob, problemID, submissionSource); status != http.StatusAccepted {
		t.Errorf("another user: got %d %s, want 202", status, body)
	}
	if n := countSubmissions(t, api); n != 2 {
		t.Errorf("stored %d submissions, want 2", n)
	}
}

// Losing the submission storage after authentication is a 503 without details.
func TestSubmissions_StorageFailure(t *testing.T) {
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", nil)
	problemID := seedProblem(t, api, "published")
	getMe(t, api.url, token) // Provision the user before the table is locked.

	tx, err := api.pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(t.Context(), "LOCK TABLE submissions IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatalf("lock submissions: %v", err)
	}

	status, body := submit(t, api, token, problemID, submissionSource)
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	want := `{"error":{"code":"service_unavailable","message":"Submission service unavailable."}}`
	if status != http.StatusServiceUnavailable || strings.TrimSpace(body) != want {
		t.Errorf("got %d %s, want 503 %s", status, body, want)
	}
	if n := countSubmissions(t, api); n != 0 {
		t.Errorf("stored %d submissions, want 0", n)
	}
}
