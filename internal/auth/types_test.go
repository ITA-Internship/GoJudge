package auth

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	exactASCII := strings.Repeat("a", maxEmailLen)
	exactUnicode := strings.Repeat("ї", maxEmailLen)

	tests := []struct {
		name  string
		input string
		want  *string
	}{
		{
			name:  "valid email",
			input: "learner@example.com",
			want:  strPtr("learner@example.com"),
		},
		{
			name:  "empty string",
			input: "",
			want:  nil,
		},
		{
			name:  "exact 320 ASCII chars",
			input: exactASCII,
			want:  strPtr(exactASCII),
		},
		{
			name:  "exceeds 320 chars",
			input: strings.Repeat("a", maxEmailLen+1),
			want:  nil,
		},
		{
			name:  "exact 320 multibyte runes",
			input: exactUnicode,
			want:  strPtr(exactUnicode),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeEmail(tc.input)
			assertStringPtr(t, got, tc.want)
		})
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	exactASCII := strings.Repeat("a", maxDisplayNameLen)
	exactUnicode := strings.Repeat("ї", maxDisplayNameLen)

	tests := []struct {
		name  string
		input string
		want  *string
	}{
		{
			name:  "regular name",
			input: "Learner",
			want:  strPtr("Learner"),
		},
		{
			name:  "trims surrounding whitespace",
			input: "  Oleksiy \t\n",
			want:  strPtr("Oleksiy"),
		},
		{
			name:  "empty string",
			input: "",
			want:  nil,
		},
		{
			name:  "whitespace only",
			input: "   \t\n ",
			want:  nil,
		},
		{
			name:  "exact 100 chars",
			input: exactASCII,
			want:  strPtr(exactASCII),
		},
		{
			name:  "truncates multibyte runes to 100",
			input: strings.Repeat("ї", maxDisplayNameLen+5),
			want:  strPtr(exactUnicode),
		},
		{
			name:  "trims before checking length",
			input: "  " + exactASCII + "  ",
			want:  strPtr(exactASCII),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeDisplayName(tc.input)
			assertStringPtr(t, got, tc.want)
		})
	}
}

// strPtr returns a pointer to s for concise table-driven test cases.
func strPtr(s string) *string {
	return &s
}

// assertStringPtr compares two *string values safely without risking a nil dereference.
func assertStringPtr(t *testing.T, got, want *string) {
	t.Helper()

	if want == nil {
		if got != nil {
			t.Fatalf("got %q, want nil", *got)
		}
		return
	}
	if got == nil {
		t.Fatalf("got nil, want %q", *want)
	}
	if *got != *want {
		t.Fatalf("got %q, want %q", *got, *want)
	}
}
