# Authorization

Status: draft (F01-02a #77, F01-02b #86).

Authentication (F01-01) answers "who is the caller?" and stores the user,
with the role read from PostgreSQL, in the request context. Authorization
answers "may this caller use this endpoint?" and only reads that user.

## Role middleware (F01-02a)

`middleware.RequireRole(logger, roles...)` lets a request through only when the
authenticated user holds one of `roles`. It must run after `Authenticate`:

```go
r.With(middleware.Authenticate(authService, logger),
	middleware.RequireRole(logger, user.RoleAdministrator)).
	Post("/api/v1/admin/...", handler)
```

| Situation | Status | Error code |
|---|---|---|
| No authenticated user in the context | 401 | `unauthorized` |
| User without an allowed role | 403 | `forbidden` |
| User with an allowed role | handler response | — |

The role is never taken from the request (query, headers, body).

Every denial is logged as `authorization denied` with `request_id` and
`reason_code`:

| `reason_code` | Level | `user_id` logged |
|---|---|---|
| `no_authenticated_user` | `ERROR`: `Authenticate` is missing in front | no |
| `role_not_allowed` | `WARN` | yes, when the user has an ID |

Tokens and `Authorization` header values are never logged.

`RequireRole` panics at start-up when it is given no role or an unknown role.

## Endpoint policy (F01-02b)

Deny by default: every route needs a valid token unless it is in the public
allow-list `routes.PublicRoutes`.

| Group | Middleware | No / invalid token | Learner | Administrator |
|---|---|---|---|---|
| public (allow-list) | none | allowed | allowed | allowed |
| authenticated | `Authenticate` | 401 | allowed | allowed |
| administrator | `Authenticate` + `RequireRole(administrator)` | 401 | 403 | allowed |

| Method | Path | Group |
|---|---|---|
| `GET` | `/livez` | public |
| `GET` | `/readyz` | public |
| `GET` | `/api/v1/me` | authenticated |

There are no administrator endpoints yet, so a 403 on a route (#86 AC-03) is
not applicable. `RequireRole` itself is tested in F01-02a. The first
administrator endpoint adds the group and a 403 test for its route.

### Adding an endpoint

`app.NewServer` mounts all API routes through `routes.Register`.

- Authenticated endpoint: add it to the group that uses `Authenticate`.
- Administrator endpoint: add it to a group that uses `Authenticate` and then
  `RequireRole` with `user.RoleAdministrator`.
- Public endpoint: register it outside these groups, add it to
  `routes.PublicRoutes` and set `security: []` for it in `api/openapi.yaml`.

`TestDefaultDenial` (`internal/app`) sends an anonymous request to every route
of the real server that is not in the allow-list and fails unless the answer is
401, so a route added without authentication is caught by the tests.
