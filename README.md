# Inviter API

Go service with **MongoDB**: users send an email and an **invitation code** on **`POST /api/v1/invitations/{code}`**. Each code allows at most **N** uses (N from **1** to **1000**). The same email cannot register twice with the **same** code, but can use **different** codes.

### Business API vs operational routes

The **feature request** specifies **one** HTTP endpoint for saving signups. This repo **adds** **`GET /health`**, **`GET /ready`**, and **Swagger** under **`/swagger/...`** — for health checks and API docs. Those are **support** routes, not extra registration APIs. The signup endpoint is still **one**: **`POST /api/v1/invitations/{code}`**.

## What it does

- **`GET /health`** — is the server process up? (HTTP **200**, empty body).
- **`GET /ready`** — can the app reach MongoDB? (**200** or **503**).
- **`GET /swagger/index.html`** — API docs in the browser (spec: **`internal/api/swagger_static/swagger.yaml`**).
- **`POST /api/v1/invitations/{code}`** — JSON `{"Email":"user@example.com"}`; **no response body**, only an HTTP status:

  | Code | Meaning |
  |------|---------|
  | **200** | Accepted |
  | **400** | Bad JSON, missing `"Email"`, or invalid email |
  | **404** | Unknown invitation code |
  | **409** | Same email already registered for this code |
  | **410** | Invitation usage limit reached |
  | **415** | `Content-Type` is not `application/json` |
  | **500** | Internal error |
- **MongoDB:** collections `invitations` and `invitation_registrations`; indexes and seed data via **`inviter-migrate`** (separate process from the API).
- **Seed codes:** `twitter-reg1`, `telegram-test`, `instagram-hello` (limits in seed code under `internal/repository`).
- **Logging:** JSON logs to stdout (`log/slog`); `request_id` on requests (chi).

Not in scope: sending email, admin UI, creating invites over HTTP.

## Layout

| Path | Role |
|------|------|
| `cmd/inviter-api` | HTTP server |
| `cmd/inviter-migrate` | Indexes + seed |
| `internal/api`, `internal/service`, `internal/repository` | Application code |
| `e2e/` | E2E tests (`go test -tags=e2e`) |

## Quick start

1. Install **Go 1.24+**, **GNU Make**, and **Docker** with Compose **v2.20+** (for `docker compose up --wait`).
2. From the repo root, run:

```bash
make dev
```

This starts MongoDB in Docker, waits until it is healthy, runs migrate, then runs the API **on your machine** (not inside the `app` container).

The API listens on **`:3000`** by default (`config.json` or **`HTTP_ADDR`** / **`HTTP_PORT`** — see [DEPLOYMENT.md](docs/DEPLOYMENT.md)). Stop containers: `make docker-down` (or `docker compose down`).

**Tests:** `make test` (quick; integration skips if Mongo is not set up); `make test-all` (Mongo in Docker + full tests). See [TESTING.md](docs/TESTING.md).

More commands and **curl** examples: [DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Docs

| File | Topic |
|------|--------|
| [Makefile](Makefile) | `make help` — build, test, dev, Docker |
| [DEPLOYMENT.md](docs/DEPLOYMENT.md) | Config, local run, Docker, manual requests |
| [TESTING.md](docs/TESTING.md) | Unit, integration, e2e |

**E2E:** `make e2e` runs with **`-v`** so you see each test and logs. Without **`-v`**, Go often prints only one `ok` line for the package.
