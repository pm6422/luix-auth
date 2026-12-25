# Luix Passport

Lightweight, Logto-compatible OIDC Authorization Server and IAM console written in Go with React 19, PostgreSQL 18, and `zitadel/oidc/v3`.

## Architecture

- **Public server (`:3011`)**: OIDC endpoints (`/oidc/*`), sign-in experience SPA (`/sign-in`, `/access-denied`, `/error`), and social callbacks (`/callback/{slug}`).
- **Admin server (`:3012`)**: Management console SPA, isolated admin cookie auth (`/api/admin/auth/*`), and dual-auth Management API (`/api/v1/*`, admin session + CSRF or M2M `ES384` `at+jwt`).
- **Single binary**: Both Vite frontends and `goose` SQL migrations are embedded via `go:embed`.
- **Security defaults**: Pure Argon2id (`19 MiB`, `t=2`, `p=1`, semaphore limit `2`), `ES384` signing keys with zero-downtime JWKS rotation, AES-256-GCM envelope encryption, browser-binding interaction cookies, and atomic single-use auth code replay detection.

## Local Development

1. Ensure PostgreSQL 18 is running with an empty `luix_passport` database.
2. Copy `.env.example` to `.env` and fill in `POSTGRES_PASSWORD` and `PASSPORT_SECRET_KEY` (`openssl rand -base64 32`).
3. Install frontend dependencies once:
   ```bash
   npm --prefix web install
   ```
4. Start backend and both Vite HMR dev servers (`:3013` Experience, `:3014` Console):
   ```bash
   npm run dev
   ```

Useful commands:

```bash
npm run dev:backend   # Backend only (DEV_VITE_ENABLED=false)
npm run build:ui      # Typecheck + build both SPAs into web/dist/
npm run lint:style    # Run @luixtech/ui style linter
npm run sqlc          # Regenerate internal/db/ from db/queries/
npm run stop          # Stop local dev processes on ports 3011-3014
```

## Docker Deployment

### Shared Infrastructure / Arcane (`docker-compose.yml`)

Connects to an existing PostgreSQL instance over the external `${DOCKER_NETWORK:-luixtech-net}` network:

```bash
docker compose up -d
```

Required environment variables:

- `POSTGRES_PASSWORD` (special characters are URL-encoded automatically)
- `PASSPORT_SECRET_KEY` (`openssl rand -base64 32`; back up separately from database backups)

Recommended for initial setup:

- `ENDPOINT` (e.g. `https://passport.luixtech.com`)
- `PASSPORT_ADMIN_ENDPOINT` (e.g. `https://passport-admin.luixtech.com`)
- `PASSPORT_INIT_ADMIN_USERNAME` and `PASSPORT_INIT_ADMIN_PASSWORD` (created only when `admin_users` is empty; safe to remove afterwards)

### Standalone (`docker-compose.standalone.yml`)

Includes a bundled PostgreSQL 18 container with HTTP-friendly local defaults:

```bash
docker compose -f docker-compose.standalone.yml up -d
```

## Key Endpoints

- Discovery: `${ENDPOINT}/oidc/.well-known/openid-configuration`
- Authorization: `${ENDPOINT}/oidc/auth`
- Token: `${ENDPOINT}/oidc/token`
- UserInfo: `${ENDPOINT}/oidc/me`
- End Session: `${ENDPOINT}/oidc/session/end`
- JWKS: `${ENDPOINT}/oidc/jwks`
- Health checks: `:3011/healthz` and `:3012/healthz`
- Built-in Management API indicator: `${ENDPOINT}/api`

## Environment Variable Aliases

Primary names used in Compose and `.env.example` have backward-compatible runtime aliases:

| Compose / `.env.example` | Runtime Alias |
| --- | --- |
| `POSTGRES_*` | `DB_URL` / `DATABASE_URL` |
| `PASSPORT_SECRET_KEY` | `APP_SECRET_KEY` |
| `PASSPORT_ADMIN_ENDPOINT` | `ADMIN_ENDPOINT` |
| `PASSPORT_INIT_ADMIN_USERNAME` | `INIT_ADMIN_USERNAME` |
| `PASSPORT_INIT_ADMIN_PASSWORD` | `INIT_ADMIN_PASSWORD` |
