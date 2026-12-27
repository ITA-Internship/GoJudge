package submission

import (
	"time"

	"github.com/google/uuid"
)

type SubmissionDispatchEvent struct {
	SubmissionID uuid.UUID
	ProblemID    uuid.UUID
	UserID       uuid.UUID
	SubmittedAt  time.Time
}
