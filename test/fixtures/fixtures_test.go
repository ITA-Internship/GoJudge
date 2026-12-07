// Package fixtures_test validates the reference problems in testdata.
// It runs only the trusted solutions committed to this repository.
package fixtures_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type problem struct {
	Package string `json:"package"`
	Limits  struct {
		TimeMs int `json:"timeMs"`
	} `json:"limits"`
}

var negativeCases = map[string]string{
	"wrong-answer":  "WRONG_ANSWER",
	"compile-error": "COMPILATION_ERROR",
	"runtime-error": "RUNTIME_ERROR",
	"timeout":       "TIME_LIMIT_EXCEEDED",
}

func TestFixtures(t *testing.T) {
	for _, name := range problems(t) {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("testdata", name)
			var p problem
			readJSON(t, filepath.Join(dir, "problem.json"), &p)
			if p.Package == "" || p.Limits.TimeMs <= 0 {
				t.Fatal("problem.json needs a package and a positive time limit")
			}
			if read(t, filepath.Join(dir, "statement.md")) == "" {
				t.Fatal("statement.md is empty")
			}

			solutions := map[string]string{
				"reference/solution.go": "ACCEPTED",
				"starter.go":            "WRONG_ANSWER",
			}
			for c, want := range negativeCases {
				var expected struct {
					Verdict string `json:"verdict"`
				}
				readJSON(t, filepath.Join(dir, "negative", c, "expected.json"), &expected)
				if expected.Verdict != want {
					t.Errorf("%s: expected.json says %q, want %q", c, expected.Verdict, want)
				}
				solutions["negative/"+c+"/solution.go"] = expected.Verdict
			}

			for file, want := range solutions {
				t.Run(file, func(t *testing.T) {
					t.Parallel()
					got, out := judge(t, dir, file, p)
					if got != want {
						t.Errorf("verdict = %s, want %s\n%s", got, want, out)
					}
				})
			}
		})
	}
}

func TestHiddenContentIsNotPublic(t *testing.T) {
	for _, name := range problems(t) {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("testdata", name)
			var public string
			for _, f := range []string{"starter.go", "statement.md", "sample_test.go"} {
				public += read(t, filepath.Join(dir, f))
			}

			checked := 0
			for _, line := range strings.Split(read(t, filepath.Join(dir, "hidden_test.go")), "\n") {
				line = strings.TrimSpace(line)
				// Test case rows and test function names must stay private.
				if rest, ok := strings.CutPrefix(line, "func "); ok {
					line, _, _ = strings.Cut(rest, "(")
				} else if !strings.HasPrefix(line, "{") {
					continue
				}
				checked++
				if strings.Contains(public, line) {
					t.Errorf("public files contain hidden content: %s", line)
				}
			}
			if checked < 2 {
				t.Fatal("no hidden test cases found")
			}
		})
	}
}

// problems lists the problem directories in testdata.
func problems(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("no problems in testdata")
	}
	return names
}

// judge compiles one solution with the problem's tests, runs them and
// returns the CON-01 verdict together with the output.
func judge(t *testing.T, dir, solution string, p problem) (string, string) {
	t.Helper()
	work := t.TempDir()
	files := map[string]string{
		"go.mod":         "module " + p.Package + "\n\ngo 1.27\n",
		"solution.go":    read(t, filepath.Join(dir, solution)),
		"sample_test.go": read(t, filepath.Join(dir, "sample_test.go")),
		"hidden_test.go": read(t, filepath.Join(dir, "hidden_test.go")),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	binary := filepath.Join(work, "solution.test")
	build := exec.Command("go", "test", "-c", "-o", binary, ".") // #nosec G204 -- trusted fixture
	build.Dir = work
	build.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		return "COMPILATION_ERROR", string(out)
	}

	// The time limit covers only the run, not the compilation.
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.Limits.TimeMs)*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary).CombinedOutput() // #nosec G204 -- trusted fixture

	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return "TIME_LIMIT_EXCEEDED", string(out)
	case err == nil:
		return "ACCEPTED", string(out)
	case !errors.As(err, &exit):
		t.Fatalf("cannot run tests: %v", err)
		return "", ""
	case exit.ExitCode() == 1: // a failed test
		return "WRONG_ANSWER", string(out)
	default: // a panic or a crash
		return "RUNTIME_ERROR", string(out)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- path inside testdata
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(read(t, path)), v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
