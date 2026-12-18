# Sum Handler

Write an HTTP handler that adds two integers taken from the query string.

Implement in package `sumhandler`:

```go
func NewHandler() http.Handler
```

## Rules

- `GET` with integer parameters `a` and `b` returns status `200`, header
  `Content-Type: application/json` and body `{"sum": <a+b>}`.
- A missing or non-integer `a` or `b` returns status `400`.
- Any method other than `GET` returns status `405`.

The body of an error response is not checked.

## Constraints

- `-1000000000 <= a, b <= 1000000000`

## Example

`GET /sum?a=2&b=3` returns `200` with `{"sum":5}`.
