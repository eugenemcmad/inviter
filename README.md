# Inviter API

Go service backed by **MongoDB**: one HTTP endpoint to register interest by **invitation code**, with a per-code usage limit **N** and at most one registration per **(code, email)** pair.

## What it does

- **`GET /health`** — liveness (HTTP **200**, empty body).
- **`GET /ready`** — readiness: HTTP **200** if MongoDB is reachable, **503** otherwise.
- **`GET /swagger/index.html`** — Swagger UI (OpenAPI: **`internal/api/swagger_static/swagger.yaml`**).
- **`POST /api/v1/invitations/{code}`** — JSON `{"Email":"user@example.com"}`; responses have **no body**; status codes include 200, 400, 404, 409, 415, 500.
- **MongoDB** collections `invitations` and `invitation_registrations`; indexes and seed data are applied by **`inviter-migrate`** (separate from the API process).
- **Seed codes:** `twitter-reg1`, `telegram-test`, `instagram-hello` (with configured limits — see `internal/repository` seed).
- **Logging:** `log/slog` JSON to stdout; `request_id` via chi.

Not in scope: sending email, admin UI, creating invites over HTTP.

## Layout

| Path | Role |
|------|------|
| `cmd/inviter-api` | HTTP server |
| `cmd/inviter-migrate` | Indexes + seed |
| `internal/api`, `internal/service`, `internal/repository` | Application code |
| `e2e/` | E2E tests (`go test -tags=e2e`) |

## Quick start

1. **Go 1.24+** and **Docker** with Compose **v2.20+** (for `docker compose up --wait`).
2. From the repo root, **one command** starts MongoDB (container), waits until it is healthy, runs migrations, then the API on the host:

```bash
make dev
```

API listens on **`:3000`** (see **`config.json`**). Stop Mongo when done: `make docker-down` (or `docker compose down`).

**Full test run** (Mongo + migrate + `go test ./...` with integration tests): `make test-all`.

More options and **curl**: **[docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)**.

## Docs

| File | Topic |
|------|--------|
| [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | Env vars, local run, Docker, manual checks |
| [docs/TESTING.md](docs/TESTING.md) | Unit, race, integration, e2e |

Use **`make help`** for targets (`dev`, `test-all`, `build`, `test`, `e2e`, …).
