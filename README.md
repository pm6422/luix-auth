# Luix Auth

Small self-hosted sign-in service for your own applications, built with Spring Authorization Server.

- **OpenID Connect**: authorization code with PKCE, refresh tokens and sign-out
- **Machine to machine**: client credentials for services that call each other
- **Sign-in** with username or email and password, and optionally with Google and GitHub
- **Console** for users and applications, with the roles administrator and user

There is no self-registration: an administrator creates the users. Google and GitHub accounts can sign in when a user has the same verified email address.

![Signing in to an application](docs/images/sign-in.png)

![Applications](docs/images/applications.png)

![Users](docs/images/users.png)

## Modules

| Module | Purpose |
| :--- | :--- |
| `luix-auth-api` | The server: Java 25, Spring Boot 4, jOOQ, Liquibase, PostgreSQL |
| `luix-auth-ui` | Sign-in page and console: React, Vite, [`@luixtech/ui`](https://www.npmjs.com/package/@luixtech/ui) |
| `luix-auth-client` | Sample application that signs in with Luix Auth and calls an API |
| `luix-auth-resource-server` | Sample API that accepts the access tokens |

## Connecting an Application

Add it under **Applications**. The client secret is shown only once.

| Setting | Value |
| :--- | :--- |
| Issuer | `APP_URL`, for example `https://auth.example.com` |
| Discovery | `<APP_URL>/.well-known/openid-configuration` |
| Scopes | `openid profile email roles offline_access` |
| Roles claim | `roles` contains `admin` or `user` |

- **Web**: has a server that keeps the secret. PKCE is required.
- **SPA**: runs only in the browser, without a secret and without refresh tokens. PKCE is required.
- **M2M**: calls APIs as itself, without a user.

The audience of an access token is the API resources of the application, or its client ID if there are none.

## Development

Requires Java 25, Node.js 24 and Docker.

```bash
cp .env.example .env    # APP_SECRET_KEY and INIT_ADMIN_PASSWORD are needed
npm run dev:docker      # Local PostgreSQL
(cd luix-auth-ui && npm ci)
npm run dev
```

The API (`http://localhost:3051`) also starts the Vite dev server; open `http://localhost:3055`.

| Command | Purpose |
| :--- | :--- |
| `npm run test:backend` | Run the backend tests (they start PostgreSQL in Docker) |
| `npm run lint:frontend` | Check the UI styles |
| `npm run build:frontend` | Type-check and build the UI |
| `npm run stop` | Stop the local programs, including the samples |

### Samples

1. Add a **Web** application with the redirect address `http://localhost:3057/login/oauth2/code/luix-auth`, the address after sign-out `http://localhost:3057/` and the API resource `http://localhost:3058/api`.
2. Add an **M2M** application with the same API resource.
3. Enter both in `.env` as `SAMPLE_*`, then run `npm run dev:resource-server` and `npm run dev:client`.
4. Open `http://localhost:3057`.

## Deployment

CI builds an image for each changed module on pushes to `main`. [docker-compose.yml](docker-compose.yml) runs them in the external Docker network `luixtech-net`, which must contain a PostgreSQL with an empty `luix_auth` database. Set the required variables of [.env.example](.env.example).

The site is published on port `3050`. The proxy in front of it must send `X-Forwarded-Proto`.

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `SESSION_TIMEOUT_DAYS` | `30` | Session lifetime |
| `COOKIE_SECURE` | *(automatic)* | Forces the `Secure` flag of the cookie on or off; by default it follows whether the request used HTTPS |

These two are not passed through by the Compose file; add them under `environment` when needed.

## GitHub Actions Secrets

All are optional; steps are skipped if their secret is missing.

| Secret | Use |
| :--- | :--- |
| `ARCANE_WEBHOOK_URL` | Starts the deployment after the images were built |
| `APP_URL` | Checks that the application is ready again |
| `NTFY_CI_URL` | Address of the ntfy topic for build messages |

## License

Licensed under the [Apache License 2.0](./LICENSE.txt).

Icons: [Remix Icon](https://remixicon.com) ([Remix Icon License 1.0](https://github.com/Remix-Design/RemixIcon/blob/master/License)).
