package problem_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/google/uuid"
)

func TestNewProblemValidate(t *testing.T) {
	tests := []struct {
		name    string
		in      problem.NewProblem
		wantErr string // empty: valid
	}{
		{"valid draft", problem.NewProblem{Title: "Two Sum", Difficulty: 800, Status: problem.StatusDraft}, ""},
		{"valid published", problem.NewProblem{Title: "Two Sum", Difficulty: 800, Status: problem.StatusPublished}, ""},
		{"title at max length in characters", problem.NewProblem{Title: strings.Repeat("я", problem.MaxTitleLength), Status: problem.StatusDraft}, ""},
		{"empty title", problem.NewProblem{Title: "", Status: problem.StatusDraft}, "title"},
		{"blank title", problem.NewProblem{Title: " \t\n\u00a0\u3000", Status: problem.StatusDraft}, "title"},
		{"title too long", problem.NewProblem{Title: strings.Repeat("я", problem.MaxTitleLength+1), Status: problem.StatusDraft}, "title"},
		{"empty status", problem.NewProblem{Title: "T", Status: ""}, "status"},
		{"unknown status", problem.NewProblem{Title: "T", Status: "archived"}, "status"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, problem.ErrInvalidProblem) {
				t.Fatalf("Validate() = %v, want ErrInvalidProblem", err)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %q, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestStatusValid(t *testing.T) {
	for s, want := range map[problem.Status]bool{
		problem.StatusDraft:     true,
		problem.StatusPublished: true,
		"":                      false,
		"PUBLISHED":             false,
		"archived":              false,
	} {
		if got := s.Valid(); got != want {
			t.Errorf("Status(%q).Valid() = %v, want %v", s, got, want)
		}
	}
}

func TestCursorOf(t *testing.T) {
	s := problem.Summary{ID: uuid.New(), Title: "Two Sum", Difficulty: 800}
	want := problem.Cursor{Difficulty: 800, Title: "Two Sum", ID: s.ID}
	if got := problem.CursorOf(s); got != want {
		t.Fatalf("CursorOf = %+v, want %+v", got, want)
	}
}
