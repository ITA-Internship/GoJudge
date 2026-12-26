package problem

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxSearchLength is the maximum length of a title search in characters
// (Unicode code points), after leading and trailing spaces are removed
// (SPEC-F02 FR-11).
const MaxSearchLength = 100

// ErrInvalidSearch means the title search breaks a rule of SPEC-F02 FR-11:
// it is longer than MaxSearchLength or contains NUL. F02-02 maps it to
// 400 validation_error.
var ErrInvalidSearch = errors.New("invalid title search")

// TitleSearch is a normalised title search (SPEC-F02 FR-11). The zero value
// means "no search": every published problem matches.
//
// A problem matches when every word of the search is the start of a word in
// its title. Words are runs of letters and digits, compared in lower case.
// Every other character only separates words, so no input is ever read as a
// search operator. Build values with ParseTitleSearch.
type TitleSearch struct {
	words []string
}

// ParseTitleSearch normalises the raw q parameter (SPEC-F02 FR-11):
//   - a q that contains NUL is rejected;
//   - leading and trailing spaces are removed, and a q longer than
//     MaxSearchLength characters after that is rejected;
//   - the rest is split into lower-case words of letters and digits.
//
// An empty q, or one with no letters or digits (only spaces or only
// punctuation), is the zero TitleSearch: no search. A rejected q wraps
// ErrInvalidSearch.
func ParseTitleSearch(q string) (TitleSearch, error) {
	if strings.ContainsRune(q, 0) {
		return TitleSearch{}, fmt.Errorf("%w: contains NUL", ErrInvalidSearch)
	}
	trimmed := strings.TrimSpace(q)
	if n := utf8.RuneCountInString(trimmed); n > MaxSearchLength {
		return TitleSearch{}, fmt.Errorf("%w: %d characters, maximum is %d", ErrInvalidSearch, n, MaxSearchLength)
	}
	return TitleSearch{words: splitWords(trimmed)}, nil
}

// IsZero reports whether s is "no search".
func (s TitleSearch) IsZero() bool { return len(s.words) == 0 }

// Words returns the normalised words: lower case, letters and digits only,
// never empty strings. The result is a copy.
func (s TitleSearch) Words() []string {
	out := make([]string, len(s.words))
	copy(out, s.words)
	return out
}

// Key returns the canonical form of s: its words joined by single spaces,
// or "" for no search. Two raw values that search for the same thing, such
// as "  Two SUM " and "two sum", have the same Key. F02-02 binds page
// tokens to it (FR-10).
func (s TitleSearch) Key() string { return strings.Join(s.words, " ") }

// Matches reports whether title matches s under the FR-11 rule. The zero
// TitleSearch matches every title. The PostgreSQL adapter implements the
// same rule with full-text search; this method is the reference for the
// in-memory test doubles.
func (s TitleSearch) Matches(title string) bool {
	if s.IsZero() {
		return true
	}
	titleWords := splitWords(title)
	for _, w := range s.words {
		if !anyHasPrefix(titleWords, w) {
			return false
		}
	}
	return true
}

// splitWords lower-cases text and splits it into runs of letters and
// digits. Every other rune, invalid UTF-8 included, is a separator.
func splitWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func anyHasPrefix(words []string, prefix string) bool {
	for _, w := range words {
		if strings.HasPrefix(w, prefix) {
			return true
		}
	}
	return false
}
