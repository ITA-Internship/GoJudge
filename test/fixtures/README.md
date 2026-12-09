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

Negative cases: `wrong-answer`, `compile-error`, `runtime-error`, `timeout`
Only standard library is used (C04-OQ-12 is open)

## Validation

`fixtures_test.go` runs each solution with the problem's tests and checks:

- the reference solution passes;
- `starter.go` compiles and fails (`WRONG_ANSWER`, CON-04 T-07);
- each negative case gets the verdict from `expected.json`;
- nothing from `hidden_test.go` appears in `starter.go`, `statement.md` or `sample_test.go`.

```sh
go test ./test/fixtures/
```
