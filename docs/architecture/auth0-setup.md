# Auth0 Development Setup

GoJudge delegates registration, sign-in, and sign-out to Auth0 using Hosted Universal Login with Authorization Code Flow and PKCE. The React client stores access tokens in memory only and calls the Go API with `Authorization: Bearer <access_token>`. The Go API validates `RS256` signatures against the tenant JWKS endpoint and resolves application roles (`learner` or `administrator`) exclusively from PostgreSQL.

> **Security rule:** Never commit Auth0 secrets, access tokens, `.env.local` files, or test account credentials to the repository. Shared development tenant identifiers and test account details are shared only in the pinned message in the project Discord channel.

## 1. Auth0 Tenant Configuration

A development Auth0 tenant requires two resources:

### Custom API (Go API)

Create an API under **Applications -> APIs -> Create API**:

| Setting | Value |
|---------|-------|
| Name | `GoJudge API` |
| Identifier (Audience) | `https://gojudge-api` |
| JWT Profile | `Auth0` |
| Signing Algorithm | `RS256` |
| User-delegated access | Allow `GoJudge Web` (either `Per-app authorization` with `GoJudge Web` enabled under API Access, or `All apps allowed` in development) |
| Client (M2M) access | `No apps allowed` (or `Per-app authorization` with no grants) |

### Single Page Application (React Frontend)

Create an application under **Applications -> Applications -> Create Application**:

| Setting | Value |
|---------|-------|
| Name | `GoJudge Web` |
| Application Type | `Single Page Web Application` (PKCE, no client secret) |
| Allowed Callback URLs | `http://localhost:5173` |
| Allowed Logout URLs | `http://localhost:5173` |
| Allowed Web Origins | `http://localhost:5173` |
| Connections | Enable `Username-Password-Authentication` (disable social login providers) |

## 2. Environment Variables

Obtain the shared development tenant values from the pinned message in the project Discord channel (or use your own development tenant configured as above).

### Frontend (`web/.env.local`)

Copy [`web/.env.example`](../../web/.env.example) to `web/.env.local` (ignored by Git via `web/.gitignore`):

| Variable | Example format | Purpose |
|----------|----------------|---------|
| `VITE_AUTH0_DOMAIN` | `your-tenant.us.auth0.com` | Auth0 tenant hostname (no trailing path) |
| `VITE_AUTH0_CLIENT_ID` | `<spa-client-id>` | Public Client ID of the `GoJudge Web` SPA |
| `VITE_AUTH0_AUDIENCE` | `https://gojudge-api` | API identifier so Auth0 issues an RS256 JWT access token |

If any required `VITE_AUTH0_*` variable is missing or invalid, the web client stays operational and displays `Auth not configured` in the top bar.

### Go API

| Variable | Example format | Purpose |
|----------|----------------|---------|
| `GOJUDGE_AUTH0_ISSUER` | `https://your-tenant.us.auth0.com/` | Expected `iss` claim (includes the trailing `/`) and base URL for JWKS discovery |
| `GOJUDGE_AUTH0_AUDIENCE` | `https://gojudge-api` | Expected `aud` claim matching the Auth0 API identifier |

## 3. Running and Verifying Locally

1. Start the Go API server on `:8080` with PostgreSQL and the agreed `GOJUDGE_AUTH0_*` configuration.
2. Start the frontend development server:

   ```bash
   cd web
   npm ci
   npm run dev
   ```

   Vite serves the client at `http://localhost:5173` and proxies `/api/` requests to `http://localhost:8080`, avoiding browser CORS issues in local development.

3. Open `http://localhost:5173` and verify:
   - **Signed-out state:** the top bar shows `Sign up` and `Sign in`.
   - **Sign-up / Sign-in:** clicking `Sign up` or `Sign in` redirects to Auth0 Hosted Universal Login and returns to `http://localhost:5173`.
   - **Profile retrieval:** the client calls `GET /api/v1/me` with `Authorization: Bearer <token>` and displays the returned profile (`display_name`, falling back to `email` or `Account`) and server-resolved role badge.
   - **Failure handling:** stopping the API causes `/api/v1/me` to fail cleanly with an alert and manual `Retry` / `Sign out` controls (no automatic retry loop).
   - **Sign-out:** clicking `Sign out` clears local profile state and redirects through Auth0 logout back to `http://localhost:5173`.

> **Note on page reloads:** The SPA stores tokens in memory only (`cacheLocation="memory"`). Reloading the page (`F5`) relies on Auth0 silent authentication (`getAccessTokenSilently`); browsers that block third-party cookies (for example Safari ITP or strict tracking protection) will prompt the user to click `Sign in` again rather than silently restoring the session.
