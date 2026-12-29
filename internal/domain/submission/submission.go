package submission

import "github.com/google/uuid"

// Submission is a submission taken by the judge for evaluation
type Submission struct {
	ID        uuid.UUID
	ProblemID uuid.UUID
}

// Verdict is the result of an evaluation
type Verdict string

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

// Result is the outcome of one evaluation run
type Result struct {
	Verdict Verdict
}
