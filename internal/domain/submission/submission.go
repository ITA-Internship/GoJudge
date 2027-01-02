// Package submission is the submission domain of F06 (SPEC-F06, CON-01): the
// submission model, the source code rules and the Repository port.
package submission

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// MaxSourceSize is the maximum source code size in bytes (CON-05 6.1).
const MaxSourceSize = 65536

// State is a lifecycle state of a submission (CON-01 section 1).
type State string

// Lifecycle states of CON-01.
const (
	StateQueued    State = "QUEUED"
	StateRunning   State = "RUNNING"
	StateCompleted State = "COMPLETED"
	StateFailed    State = "FAILED"
	StateCancelled State = "CANCELLED"
)

// Verdict is the result of an evaluation (CON-01).
type Verdict string

// Verdicts of CON-01.
const (
	VerdictAccepted            Verdict = "ACCEPTED"
	VerdictWrongAnswer         Verdict = "WRONG_ANSWER"
	VerdictCompilationError    Verdict = "COMPILATION_ERROR"
	VerdictRuntimeError        Verdict = "RUNTIME_ERROR"
	VerdictTimeLimitExceeded   Verdict = "TIME_LIMIT_EXCEEDED"
	VerdictMemoryLimitExceeded Verdict = "MEMORY_LIMIT_EXCEEDED"
	VerdictOutputLimitExceeded Verdict = "OUTPUT_LIMIT_EXCEEDED"
	VerdictInternalError       Verdict = "INTERNAL_ERROR"
)

// Submission is a stored submission. The API returns it (SPEC-F06 FR-07) and
// the judge evaluates it. It has no source code, so the code cannot leak into
// responses or logs.
type Submission struct {
	ID        uuid.UUID
	ProblemID uuid.UUID
	State     State
	Verdict   *Verdict // nil until the submission is COMPLETED or FAILED
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewSubmission is the input for creating a submission. UserID must come from
// the authenticated caller, never from the request body (SPEC-F06 FR-02).
type NewSubmission struct {
	UserID     uuid.UUID
	ProblemID  uuid.UUID
	SourceCode string
}

// Result is the outcome of one evaluation run.
type Result struct {
	Verdict Verdict
}

var (
	// ErrInvalidSource means the source code is blank, contains NUL or is not
	// valid UTF-8 (400 validation_error).
	ErrInvalidSource = errors.New("invalid source code")

	// ErrSourceTooLarge means the source code is longer than MaxSourceSize
	// (413 payload_too_large).
	ErrSourceTooLarge = errors.New("source code is too large")

	// ErrProblemNotFound means the problem does not exist or is not published
	// (404 not_found).
	ErrProblemNotFound = errors.New("problem not found")

	// ErrAlreadyActive means the user already has a QUEUED or RUNNING
	// submission for this problem (409 submission_in_progress).
	ErrAlreadyActive = errors.New("submission already in progress")

	// ErrUnavailable means the storage could not answer
	// (503 service_unavailable).
	ErrUnavailable = errors.New("submission storage unavailable")
)

// Validate checks the source code rules of SPEC-F06 FR-04. Error messages
// never contain the source code.
func (n NewSubmission) Validate() error {
	switch {
	case len(n.SourceCode) > MaxSourceSize:
		return fmt.Errorf("%w: %d bytes, maximum is %d", ErrSourceTooLarge, len(n.SourceCode), MaxSourceSize)
	case strings.TrimSpace(n.SourceCode) == "":
		return fmt.Errorf("%w: must not be blank", ErrInvalidSource)
	case strings.ContainsRune(n.SourceCode, 0):
		return fmt.Errorf("%w: must not contain NUL", ErrInvalidSource)
	case !utf8.ValidString(n.SourceCode):
		return fmt.Errorf("%w: must be valid UTF-8", ErrInvalidSource)
	default:
		return nil
	}
}

// Repository is the driven port for submission storage.
type Repository interface {
	// Create stores a QUEUED submission without a verdict. It returns
	// ErrProblemNotFound, ErrAlreadyActive or ErrUnavailable (checked with
	// errors.Is), and stores nothing when it fails.
	Create(ctx context.Context, n NewSubmission) (Submission, error)
}
