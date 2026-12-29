# Mocking in Go unit tests

GoJudge uses [`mockery`](https://vektra.github.io/mockery/) (v3) with `github.com/stretchr/testify/mock` to generate interface mocks instead of hand-writing boilerplate stubs in unit tests.

## Conventions

- Configuration lives in [`.mockery.yml`](../../.mockery.yml) at the repository root and uses mockery v3 defaults (`template: testify`, typed `.EXPECT()` helpers, `goimports` formatting).
- Generated mock files are placed directly in the test package that uses them with the filename pattern `mock_<interface>_test.go`. Because of the `_test.go` suffix, `github.com/stretchr/testify` is never compiled into production binaries (`cmd/gojudge`, `cmd/orchestrator`).
- Do not edit generated `mock_*_test.go` files by hand. Update `.mockery.yml` and re-run `mockery`.

## Installing and running mockery

`mockery` is a local CLI tool (like `sqlc` and `golangci-lint`) and is not added to `go.mod`:

```bash
go install github.com/vektra/mockery/v3@latest
```

Regenerate all configured mocks from the repository root:

```bash
mockery
```

## Adding a mock for an interface

Add the package and interface under `packages` in `.mockery.yml`:

- **Same package** (test lives in the same package as the interface, e.g. `auth.TokenValidator` tested in `internal/core/auth`):

  ```yaml
  packages:
    github.com/ITA-Internship/GoJudge/internal/core/auth:
      interfaces:
        TokenValidator: {}
  ```

- **Cross-package consumer** (test lives in another package, e.g. `auth.Authenticator` tested in `internal/adapters/driving/http/middleware`):

  ```yaml
  packages:
    github.com/ITA-Internship/GoJudge/internal/core/auth:
      interfaces:
        Authenticator:
          config:
            dir: internal/adapters/driving/http/middleware
            pkgname: middleware
  ```

- **Multiple test packages** using the same interface (e.g. `user.Provisioner` used in both `auth` and `middleware_test`):

  ```yaml
  packages:
    github.com/ITA-Internship/GoJudge/internal/core/user:
      interfaces:
        Provisioner:
          configs:
            - dir: internal/core/auth
              pkgname: auth
            - dir: internal/adapters/driving/http/middleware
              pkgname: middleware_test
  ```

Then run `mockery` and commit `.mockery.yml` together with the generated `mock_*_test.go` files.

## Using generated mocks in tests

Create mocks with the generated `NewMock<Interface>(t)` constructor. It automatically registers `t.Cleanup` to verify `AssertExpectations(t)` when the test finishes:

```go
authenticator := NewMockAuthenticator(t)
authenticator.EXPECT().
	Authenticate(mock.Anything, "fixture-access-token").
	Return(wantUser, nil).
	Once()
```

If an expectation is not registered on a mock, calling that method fails the test immediately — so you do not need manual call counters to assert that a dependency was skipped.

## Generated mocks vs fakes

- Use `mockery` for interface ports where tests verify interactions, return values, and error handling (such as `auth.Authenticator`, `auth.TokenValidator`, `user.Provisioner`, or repository ports).
- Keep stateful test doubles and protocol simulators (such as `fakeOIDCServer` and `fakeClock` in `internal/adapters/driven/auth0/jwks_test.go`, or the contract fake in `internal/domain/problem/problemtest`) when tests exercise stateful or HTTP protocol behaviour rather than simple port calls.
