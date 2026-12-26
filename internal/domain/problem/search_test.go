package problem_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

// SPEC-F02 FR-11, AC-11, AC-12: normalisation of the q parameter.
func TestParseTitleSearch(t *testing.T) {
	tests := []struct {
		name      string
		q         string
		wantWords []string
		wantKey   string
	}{
		{"empty", "", []string{}, ""},
		{"only spaces", "   ", []string{}, ""},
		{"only punctuation", "& ! * :", []string{}, ""},
		{"one word", "sum", []string{"sum"}, "sum"},
		{"case and spaces", "  Two   SU ", []string{"two", "su"}, "two su"},
		{"operators are separators", "sum & !*", []string{"sum"}, "sum"},
		{"tsquery syntax is not kept", "a:*|b<->c", []string{"a", "b", "c"}, "a b c"},
		{"quotes are separators", `'sum' "two"`, []string{"sum", "two"}, "sum two"},
		{"letters and digits stay together", "v2 Level10", []string{"v2", "level10"}, "v2 level10"},
		{"non-latin letters", "Сума ДВОХ", []string{"сума", "двох"}, "сума двох"},
		{"invalid utf-8 is a separator", "su\xffm", []string{"su", "m"}, "su m"},
		{"exactly 100 characters", strings.Repeat("a", 100), []string{strings.Repeat("a", 100)}, strings.Repeat("a", 100)},
		{"100 characters after trimming", "  " + strings.Repeat("a", 100) + "  ", []string{strings.Repeat("a", 100)}, strings.Repeat("a", 100)},
		{"100 multi-byte characters", strings.Repeat("я", 100), []string{strings.Repeat("я", 100)}, strings.Repeat("я", 100)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := problem.ParseTitleSearch(tc.q)
			if err != nil {
				t.Fatalf("ParseTitleSearch(%q): %v", tc.q, err)
			}
			if words := got.Words(); !slices.Equal(words, tc.wantWords) {
				t.Fatalf("Words() = %q, want %q", words, tc.wantWords)
			}
			if got.Key() != tc.wantKey {
				t.Fatalf("Key() = %q, want %q", got.Key(), tc.wantKey)
			}
			if got.IsZero() != (len(tc.wantWords) == 0) {
				t.Fatalf("IsZero() = %v with words %q", got.IsZero(), tc.wantWords)
			}
		})
	}
}

// SPEC-F02 FR-11, AC-12: a q longer than 100 characters after trimming, or
// one with NUL, is rejected.
func TestParseTitleSearch_Rejects(t *testing.T) {
	tests := []struct {
		name string
		q    string
	}{
		{"101 characters", strings.Repeat("a", 101)},
		{"101 multi-byte characters", strings.Repeat("я", 101)},
		{"NUL", "sum\x00"},
		{"only NUL", "\x00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := problem.ParseTitleSearch(tc.q)
			if !errors.Is(err, problem.ErrInvalidSearch) {
				t.Fatalf("err = %v, want ErrInvalidSearch", err)
			}
			if !got.IsZero() {
				t.Fatalf("got %q on error, want the zero TitleSearch", got.Key())
			}
		})
	}
}

func TestTitleSearch_Matches(t *testing.T) {
	tests := []struct {
		q     string
		title string
		want  bool
	}{
		{"sum", "Two Sum", true},
		{"SU", "Sum of Digits", true},
		{"two su", "Two Sum", true},
		{"two su", "Sum of Digits", false},
		{"sum", "Checksum", false}, // the start of a word, not any substring
		{"sum", "Range-Sum Query", true},
		{"sum", "Binary Search", false},
		{"сум", "Сума двох чисел", true},
		{"", "Anything", true},
	}
	for _, tc := range tests {
		t.Run(tc.q+"/"+tc.title, func(t *testing.T) {
			s, err := problem.ParseTitleSearch(tc.q)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Matches(tc.title); got != tc.want {
				t.Fatalf("Matches(%q) with q %q = %v, want %v", tc.title, tc.q, got, tc.want)
			}
		})
	}
}

// Words returns a copy: changing it does not change the search.
func TestTitleSearch_WordsIsACopy(t *testing.T) {
	s, err := problem.ParseTitleSearch("two sum")
	if err != nil {
		t.Fatal(err)
	}
	s.Words()[0] = "changed"
	if s.Key() != "two sum" {
		t.Fatalf("Key() = %q after changing Words(), want \"two sum\"", s.Key())
	}
}
