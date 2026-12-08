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
			checkVerdicts(t, filepath.Join("testdata", name))
		})
	}
}

func TestHiddenContentIsNotPublic(t *testing.T) {
	for _, name := range problems(t) {
		t.Run(name, func(t *testing.T) {
			checkHiddenContent(t, filepath.Join("testdata", name))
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

// checkVerdicts runs every solution of a problem and compares the verdicts.
func checkVerdicts(t *testing.T, dir string) {
	t.Helper()
	p := loadProblem(t, dir)
	for file, want := range expectedVerdicts(t, dir) {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			got, out := judge(t, dir, file, p)
			if got != want {
				t.Errorf("verdict = %s, want %s\n%s", got, want, out)
			}
		})
	}
}

func loadProblem(t *testing.T, dir string) problem {
	t.Helper()
	var p problem
	readJSON(t, filepath.Join(dir, "problem.json"), &p)
	if p.Package == "" || p.Limits.TimeMs <= 0 {
		t.Fatal("problem.json needs a package and a positive time limit")
	}
	if read(t, filepath.Join(dir, "statement.md")) == "" {
		t.Fatal("statement.md is empty")
	}
	return p
}

// expectedVerdicts maps each solution file to the verdict it must get.
func expectedVerdicts(t *testing.T, dir string) map[string]string {
	t.Helper()
	verdicts := map[string]string{
		"reference/solution.go": "ACCEPTED",
		"starter.go":            "WRONG_ANSWER",
	}
	for name, want := range negativeCases {
		var expected struct {
			Verdict string `json:"verdict"`
		}
		readJSON(t, filepath.Join(dir, "negative", name, "expected.json"), &expected)
		if expected.Verdict != want {
			t.Errorf("%s: expected.json says %q, want %q", name, expected.Verdict, want)
		}
		verdicts["negative/"+name+"/solution.go"] = expected.Verdict
	}
	return verdicts
}

func checkHiddenContent(t *testing.T, dir string) {
	t.Helper()
	var public string
	for _, f := range []string{"starter.go", "statement.md", "sample_test.go"} {
		public += read(t, filepath.Join(dir, f))
	}
	secrets := hiddenLines(read(t, filepath.Join(dir, "hidden_test.go")))
	if len(secrets) < 2 {
		t.Fatal("no hidden test cases found")
	}
	for _, secret := range secrets {
		if strings.Contains(public, secret) {
			t.Errorf("public files contain hidden content: %s", secret)
		}
	}
}

// hiddenLines returns the test function names and test case rows.
func hiddenLines(source string) []string {
	var lines []string
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "func "); ok {
			name, _, _ := strings.Cut(rest, "(")
			lines = append(lines, name)
		} else if strings.HasPrefix(line, "{") {
			lines = append(lines, line)
		}
	}
	return lines
}

// judge compiles one solution with the problem's tests, runs them and
// returns the CON-01 verdict together with the output.
func judge(t *testing.T, dir, solution string, p problem) (string, string) {
	t.Helper()
	work := prepare(t, dir, solution, p.Package)
	binary, out, err := compile(work)
	if err != nil {
		return "COMPILATION_ERROR", out
	}
	return run(t, binary, time.Duration(p.Limits.TimeMs)*time.Millisecond)
}

// prepare copies the solution and the tests into a temporary module.
func prepare(t *testing.T, dir, solution, pkg string) string {
	t.Helper()
	work := t.TempDir()
	files := map[string]string{
		"go.mod":         "module " + pkg + "\n\ngo 1.27\n",
		"solution.go":    read(t, filepath.Join(dir, solution)),
		"sample_test.go": read(t, filepath.Join(dir, "sample_test.go")),
		"hidden_test.go": read(t, filepath.Join(dir, "hidden_test.go")),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return work
}

// compile builds the test binary and returns its path and the compiler output.
func compile(work string) (string, string, error) {
	binary := filepath.Join(work, "solution.test")
	build := exec.Command("go", "test", "-c", "-o", binary, ".") // #nosec G204 -- trusted fixture
	build.Dir = work
	build.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOPROXY=off")
	out, err := build.CombinedOutput()
	return binary, string(out), err
}

// run executes the test binary. The time limit does not include compilation.
func run(t *testing.T, binary string, limit time.Duration) (string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary).CombinedOutput() // #nosec G204 -- trusted fixture
	if ctx.Err() != nil {
		return "TIME_LIMIT_EXCEEDED", string(out)
	}
	return verdict(t, err), string(out)
}

// verdict maps the exit status of a test binary to a verdict.
func verdict(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return "ACCEPTED"
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("cannot run tests: %v", err)
	}
	if exit.ExitCode() == 1 { // a failed test
		return "WRONG_ANSWER"
	}
	return "RUNTIME_ERROR" // a panic or a crash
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
