package handlers

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

// maxSubmissionBodySize bounds the JSON body. One byte of source code takes up
// to 6 bytes in JSON (\u0041), plus space for the other JSON characters. The
// exact source code limit is checked after decoding.
const maxSubmissionBodySize = 6*submission.MaxSourceSize + 16*1024

// createSubmissionRequest is the request body (SPEC-F06 7.1). Other fields,
// such as user_id, state and verdict, are ignored.
type createSubmissionRequest struct {
	SourceCode string `json:"source_code"`
}

// submissionDTO is the response body (SPEC-F06 7.1). Verdict has no omitempty:
// a missing verdict is sent as null.
type submissionDTO struct {
	ID        uuid.UUID           `json:"id"`
	ProblemID uuid.UUID           `json:"problem_id"`
	State     submission.State    `json:"state"`
	Verdict   *submission.Verdict `json:"verdict"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

// submissionCreator is the application service that the handler needs.
type submissionCreator interface {
	Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error)
}

// SubmissionHandler serves POST /api/v1/problems/{problemId}/submissions
// (F06-01). It must be registered behind middleware.Authenticate.
type SubmissionHandler struct {
	submissions submissionCreator
	logger      *slog.Logger
}

// NewSubmissionHandler returns a SubmissionHandler that uses submissions.
func NewSubmissionHandler(submissions submissionCreator, logger *slog.Logger) *SubmissionHandler {
	return &SubmissionHandler{submissions: submissions, logger: logger}
}

// ServeHTTP stores a submission and answers 202 without waiting for the judge.
func (h *SubmissionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	caller, ok := auth.UserFromContext(r.Context())
	if !ok {
		httperr.Write(w, http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired)
		return
	}
	userID, err := uuid.Parse(caller.ID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	problemID, ok := parseUUID(chi.URLParam(r, "problemId"))
	if !ok {
		httperr.Write(w, http.StatusBadRequest, httperr.CodeValidation, "Problem ID must be a UUID.")
		return
	}

	var req createSubmissionRequest
	if err := json.UnmarshalRead(http.MaxBytesReader(w, r.Body, maxSubmissionBodySize), &req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.writeError(w, r, submission.ErrSourceTooLarge)
			return
		}
		httperr.Write(w, http.StatusBadRequest, httperr.CodeValidation, "Request body must be valid JSON.")
		return
	}

	created, err := h.submissions.Create(r.Context(), submission.NewSubmission{
		UserID:     userID,
		ProblemID:  problemID,
		SourceCode: req.SourceCode,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusAccepted)
	_ = json.MarshalWrite(w, submissionDTO{
		ID:        created.ID,
		ProblemID: created.ProblemID,
		State:     created.State,
		Verdict:   created.Verdict,
		CreatedAt: created.CreatedAt.UTC(),
		UpdatedAt: created.UpdatedAt.UTC(),
	})
}

// writeError maps err to the error responses of SPEC-F06 7.1. Messages are
// fixed texts: the cause is only logged.
func (h *SubmissionHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, submission.ErrInvalidSource):
		httperr.Write(w, http.StatusBadRequest, httperr.CodeValidation,
			"Source code must not be blank and must be valid text without NUL characters.")
	case errors.Is(err, submission.ErrSourceTooLarge):
		httperr.Write(w, http.StatusRequestEntityTooLarge, httperr.CodePayloadTooLarge,
			"Source code must not be larger than 65536 bytes.")
	case errors.Is(err, submission.ErrProblemNotFound):
		httperr.Write(w, http.StatusNotFound, httperr.CodeNotFound, "Problem not found.")
	case errors.Is(err, submission.ErrAlreadyActive):
		httperr.Write(w, http.StatusConflict, httperr.CodeSubmissionInProgress,
			"A submission for this problem is already in progress.")
	case errors.Is(err, submission.ErrUnavailable):
		h.logFailure(r.Context(), err)
		httperr.Write(w, http.StatusServiceUnavailable, httperr.CodeServiceUnavailable,
			"Submission service unavailable.")
	case errors.Is(err, context.Canceled):
		// The client is gone: nobody reads the answer and nothing is broken.
		httperr.Write(w, http.StatusServiceUnavailable, httperr.CodeServiceUnavailable,
			"Submission service unavailable.")
	default:
		h.logFailure(r.Context(), err)
		httperr.Write(w, http.StatusInternalServerError, httperr.CodeInternal, "Internal server error.")
	}
}

// logFailure logs a server-side failure. Errors never contain source code.
func (h *SubmissionHandler) logFailure(ctx context.Context, err error) {
	h.logger.ErrorContext(ctx, "create submission failed",
		slog.String("error", err.Error()),
		slog.String("request_id", observability.RequestIDFromContext(ctx)),
	)
}

// parseUUID accepts only the standard 36-character form. uuid.Parse alone also
// accepts other forms, such as "urn:uuid:...".
func parseUUID(s string) (uuid.UUID, bool) {
	if len(s) != 36 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(s)
	return id, err == nil
}
