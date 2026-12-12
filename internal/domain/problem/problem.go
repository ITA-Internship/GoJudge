package problem

import "github.com/google/uuid"

type Problem struct {
	ID         uuid.UUID
	Title      string
	Difficulty int32
}
