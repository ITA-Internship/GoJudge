package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

const (
	testUserID    = "6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c"
	testProblemID = "11111111-2222-4333-8444-555555555555"
	validBody     = `{"source_code":"package main\n"}`
)

// postSubmission sends one request through a router, so that problemId is
// read from the path. An empty userID means that nobody is authenticated.
func postSubmission(t *testing.T, creator submissionCreator, userID, problemID, body string) (*httptest.ResponseRecorder, string) {
	t.Helper()

	var logs bytes.Buffer
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/api/v1/problems/{problemId}/submissions",
		NewSubmissionHandler(creator, slog.New(slog.NewJSONHandler(&logs, nil))))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/problems/"+problemID+"/submissions", strings.NewReader(body))
	if userID != "" {
		req = req.WithContext(auth.WithUser(req.Context(), user.User{ID: userID, Role: user.RoleLearner}))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec, logs.String()
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()

	if rec.Code != status || !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body.String(), status, code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestSubmissionHandler_Accepted(t *testing.T) {
	problemID := uuid.MustParse(testProblemID)
	created := time.Date(2026, 11, 17, 12, 0, 0, 0, time.FixedZone("Kyiv", 2*60*60))
	creator := newMocksubmissionCreator(t)
	creator.EXPECT().Create(mock.Anything, submission.NewSubmission{
		UserID:     uuid.MustParse(testUserID),
		ProblemID:  problemID,
		SourceCode: "package main\n",
	}).Return(submission.Submission{
		ID:        uuid.MustParse("b7e2c1a0-4f8d-4c1b-9e3a-2d1f0a9b8c7d"),
		ProblemID: problemID,
		State:     submission.StateQueued,
		CreatedAt: created,
		UpdatedAt: created,
	}, nil).Once()

	// The owner, state and verdict sent by the client must have no effect.
	rec, _ := postSubmission(t, creator, testUserID, testProblemID,
		`{"source_code":"package main\n","user_id":"someone","state":"COMPLETED","verdict":"ACCEPTED"}`)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202, body %s", rec.Code, rec.Body.String())
	}
	want := `{"id":"b7e2c1a0-4f8d-4c1b-9e3a-2d1f0a9b8c7d","problem_id":"` + testProblemID +
		`","state":"QUEUED","verdict":null,"created_at":"2026-11-17T10:00:00Z","updated_at":"2026-11-17T10:00:00Z"}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("body = %s\nwant   %s", got, want)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

// The mock has no expectations, so a call of the service fails the test.
func TestSubmissionHandler_RejectedBeforeService(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		problemID string
		body      string
		status    int
		code      string
	}{
		{"not authenticated", "", testProblemID, validBody, 401, "unauthorized"},
		{"user ID is not a UUID", "broken", testProblemID, validBody, 500, "internal_error"},
		{"problem ID is not a UUID", testUserID, "two-sum", validBody, 400, "validation_error"},
		{"problem ID in another UUID form", testUserID, strings.ReplaceAll(testProblemID, "-", ""), validBody, 400, "validation_error"},
		{"empty body", testUserID, testProblemID, "", 400, "validation_error"},
		{"malformed JSON", testUserID, testProblemID, `{"source_code":`, 400, "validation_error"},
		{"data after JSON", testUserID, testProblemID, validBody + validBody, 400, "validation_error"},
		{"source code is not a string", testUserID, testProblemID, `{"source_code":1}`, 400, "validation_error"},
		{"body over the limit", testUserID, testProblemID, `{"source_code":"` + strings.Repeat("x", maxSubmissionBodySize) + `"}`, 413, "payload_too_large"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec, _ := postSubmission(t, newMocksubmissionCreator(t), tc.userID, tc.problemID, tc.body)
			assertError(t, rec, tc.status, tc.code)
		})
	}
}

// The largest allowed source code must pass even when every byte is escaped.
func TestSubmissionHandler_FullyEscapedSourceFits(t *testing.T) {
	creator := newMocksubmissionCreator(t)
	creator.EXPECT().Create(mock.Anything, mock.MatchedBy(func(n submission.NewSubmission) bool {
		return n.SourceCode == strings.Repeat("A", submission.MaxSourceSize)
	})).Return(submission.Submission{}, nil).Once()

	rec, _ := postSubmission(t, creator, testUserID, testProblemID,
		`{"source_code":"`+strings.Repeat(`\u0041`, submission.MaxSourceSize)+`"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", rec.Code)
	}
}

func TestSubmissionHandler_ServiceErrors(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
		logged bool
	}{
		{submission.ErrInvalidSource, 400, "validation_error", false},
		{submission.ErrSourceTooLarge, 413, "payload_too_large", false},
		{submission.ErrProblemNotFound, 404, "not_found", false},
		{submission.ErrAlreadyActive, 409, "submission_in_progress", false},
		{submission.ErrUnavailable, 503, "service_unavailable", true},
		{context.Canceled, 503, "service_unavailable", false},
		{errors.New("secret detail"), 500, "internal_error", true},
	}

	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			creator := newMocksubmissionCreator(t)
			creator.EXPECT().Create(mock.Anything, mock.Anything).
				Return(submission.Submission{}, fmt.Errorf("wrapped: %w", tc.err)).Once()

			rec, logs := postSubmission(t, creator, testUserID, testProblemID, validBody)

			assertError(t, rec, tc.status, tc.code)
			if strings.Contains(rec.Body.String(), "wrapped") {
				t.Errorf("response exposes the cause: %s", rec.Body.String())
			}
			if logged := logs != ""; logged != tc.logged {
				t.Errorf("logged = %v, want %v: %s", logged, tc.logged, logs)
			}
			if strings.Contains(logs, "package main") {
				t.Errorf("log contains source code: %s", logs)
			}
		})
	}
}
