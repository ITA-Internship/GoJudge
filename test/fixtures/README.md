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
- nothing from `hidden_test.go` appears in `starter.go`, `statement.md` or `sample_test.go`.

```sh
go test ./test/fixtures/
```
