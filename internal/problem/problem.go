package problem

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// MaxTitleLength is the maximum title length in characters (Unicode code
// points), SPEC-F02 §7.2 and CON-04 C04-OQ-01. The database has the
// matching CHECK constraint from CON-05 §5.8.
const MaxTitleLength = 120

// Status is the publication status of a problem (CON-04 P-05, SPEC-F02
// §7.2). The Store adapter maps the stored value to these constants.
type Status string

const (
	// StatusDraft is a problem that the catalogue never shows (FR-02).
	StatusDraft Status = "draft"
	// StatusPublished is a problem that the catalogue lists (FR-01).
	StatusPublished Status = "published"
)

// Valid reports whether s is one of the known statuses.
func (s Status) Valid() bool {
	return s == StatusDraft || s == StatusPublished
}

// Problem is a stored problem with the catalogue fields of SPEC-F02 §7.2.
// Statement, tests and the starter template belong to F03, F07 and F09 and
// are never read here (FR-06).
//
// TODO(OQ-03): ID is a string until the ID type is agreed in CON-05 §5.8
// (proposed: UUID). The adapter converts it.
// TODO(OQ-02): Difficulty is an integer (FR-03); its value set is open, so
// no range is checked here.
type Problem struct {
	ID         string
	Title      string
	Difficulty int
	Status     Status
}

// Summary is one published problem as the catalogue lists it: ID, title
// and difficulty (FR-03). The solved state is not stored; F02-02 and F02-04
// add it (FR-05). Status is not part of a Summary, because the catalogue
// query returns published problems only.
type Summary struct {
	ID         string
	Title      string
	Difficulty int
}

// Cursor is a keyset position in the catalogue order (FR-08): difficulty,
// then title, then ID. A page starts strictly after the cursor. F02-02
// encrypts it, together with q, into the opaque page_token (SPEC-F02 §6).
type Cursor struct {
	Difficulty int
	Title      string
	ID         string
}

// CursorOf returns the cursor positioned at s.
func CursorOf(s Summary) Cursor {
	return Cursor{Difficulty: s.Difficulty, Title: s.Title, ID: s.ID}
}

// NewProblem is the input for persisting a problem. The ID is assigned by
// the Store, because the ID generation strategy (CON-05 C05-OQ-04) belongs
// to INF-05.
type NewProblem struct {
	Title      string
	Difficulty int
	Status     Status
}

// ErrInvalidProblem is returned by Repository.Create when the input breaks
// a rule of SPEC-F02 §7.2. Use errors.Is to detect it.
var ErrInvalidProblem = errors.New("invalid problem")

// validate checks the rules of SPEC-F02 §7.2:
//   - title: non-empty, at most MaxTitleLength characters;
//   - status: draft or published.
//
// TODO(OQ-02): add the difficulty range check once the value set is
// decided in CON-04 C04-OQ-02.
func (p NewProblem) validate() error {
	if p.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidProblem)
	}
	if n := utf8.RuneCountInString(p.Title); n > MaxTitleLength {
		return fmt.Errorf("%w: title has %d characters, maximum is %d", ErrInvalidProblem, n, MaxTitleLength)
	}
	if !p.Status.Valid() {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidProblem, string(p.Status))
	}
	return nil
}
