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

Every API route has an explicit access policy: `public`, `authenticated` or
`administrator`. A route without a valid policy is refused.
