package submission_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

func TestNewSubmission_Validate(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   error
	}{
		{name: "valid code", source: "package main\n"},
		{name: "exactly the maximum size", source: strings.Repeat("x", submission.MaxSourceSize)},
		{name: "empty", source: "", want: submission.ErrInvalidSource},
		{name: "whitespace only", source: "  \n\t ", want: submission.ErrInvalidSource},
		{name: "contains NUL", source: "package main\x00", want: submission.ErrInvalidSource},
		{name: "invalid UTF-8", source: "package main\xff", want: submission.ErrInvalidSource},
		{name: "one byte too long", source: strings.Repeat("x", submission.MaxSourceSize+1), want: submission.ErrSourceTooLarge},
		{name: "size is in bytes, not characters", source: strings.Repeat("ї", submission.MaxSourceSize/2+1), want: submission.ErrSourceTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := submission.NewSubmission{SourceCode: tc.source}.Validate()
			if !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}
