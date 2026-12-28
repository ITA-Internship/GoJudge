# Reference fixtures (TST-01)

Two reference problems for testing GoJudge: `binary-search` (algorithmic) and `sum-handler` (HTTP handler).

Problems are in `testdata/`, so `go test ./...` skips them

## Layout

```
testdata/<problem>/
  problem.json   // id, title, difficulty, package, symbol, limits
  statement.md
  starter.go
  sample_test.go
  hidden_test.go
  reference/solution.go   // passes all tests
  negative/<case>/solution.go   // wrong solution
  negative/<case>/expected.json   // {"verdict": "..."}
```

Only standard library is used (C04-OQ-12 is open)

## Negative cases

Every problem has the same four cases:

| Case | Verdict | The solution |
|------|---------|--------------|
| `wrong-answer` | `WRONG_ANSWER` | compiles and runs, but returns a wrong result |
| `compile-error` | `COMPILATION_ERROR` | does not compile with the tests |
| `runtime-error` | `RUNTIME_ERROR` | panics |
| `timeout` | `TIME_LIMIT_EXCEEDED` | does not finish within the time limit |

## Usage

To check a solution against a problem:

1. Put the solution as `solution.go` next to `sample_test.go` and `hidden_test.go`, in the package from `problem.json`
2. Run `go test` with the time limit from `problem.json`
3. Compare the verdict with the expected one:
   - `reference/solution.go`: `ACCEPTED`;
   - `starter.go`: `WRONG_ANSWER`;
   - `negative/<case>/solution.go`: the verdict in `expected.json`

Verdicts are from CON-01

## Validation

`fixtures_test.go` runs each solution with the problem's tests and checks:

- the reference solution passes;
- `starter.go` compiles and fails (`WRONG_ANSWER`, CON-04 T-07);
- each negative case gets the verdict from `expected.json`;
- `problem.json` has a UUID `id`, a `title`, a `difficulty` from 800 to 3500 in steps of 100 (C04-OQ-02), a `package`, a `symbol` declared in `starter.go` and positive time and memory limits;
- no hidden test function or test case appears in `starter.go`, `sample_test.go` or `statement.md`.

`hidden_test.go` is parsed for three kinds of hidden content:

- test function names;
- test cases: each row of a test case table;
- data code: any other expression that holds a constant other than `0`, `1`, `-1`, `""`, `true` or `false`,
  such as `make([]int, 100000)` or `i*2 - 100000` (calls such as `t.Errorf` are not data).

Both sides are compared in a normal form: constants are replaced by their values and variables are renamed in order,
so keyed or positional fields, formatting, number base, raw strings, named constants such as `http.StatusOK`
and variable names do not matter. In public Go files a case counts as copied when all of its values appear in the file;
a variable in a row (such as `largeArr`) is checked through the code that builds it.
In `statement.md` only a row copied as written (ignoring white space) is found.

```sh
go test ./test/fixtures/
```
