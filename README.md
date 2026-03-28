# Inviter API

Go service backed by **MongoDB**: one HTTP endpoint to register interest by **invitation code**, with a per-code usage limit **N** and at most one registration per **(code, email)** pair.

## What it does

- **`GET /health`** — liveness (HTTP **200**, empty body).
- **`GET /ready`** — readiness: HTTP **200** if MongoDB is reachable, **503** otherwise.
- **`GET /swagger/index.html`** — Swagger UI (OpenAPI: **`internal/api/swagger_static/swagger.yaml`**).
- **`POST /api/v1/invitations/{code}`** — JSON `{"Email":"user@example.com"}`; responses have **no body**. HTTP status:

  | Code | Meaning |
  |------|---------|
  | **200** | Accepted |
  | **400** | Bad JSON, missing `"Email"`, or invalid email |
  | **404** | Unknown invitation code |
  | **409** | Same email already registered for this code |
  | **410** | Invitation usage limit reached |
  | **415** | `Content-Type` is not `application/json` |
  | **500** | Internal error |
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

1. **Go 1.24+**, **GNU Make**, and **Docker** with Compose **v2.20+** (for `docker compose up --wait`).
2. From the repo root, **one command** starts MongoDB (container), waits until healthy, runs migrations, then the API on the host:

```bash
make dev
```

API listens on **`:3000`** by default (`config.json` or **`HTTP_ADDR`** / **`HTTP_PORT`** — see [DEPLOYMENT.md](docs/DEPLOYMENT.md)). Stop containers when done: `make docker-down` (or `docker compose down`).

**Tests:** unit tests — `make test`; full suite with integration (Compose Mongo + `MONGO_URI`) — `make test-all`. Details: [TESTING.md](docs/TESTING.md).

More options and **curl**: [DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Docs

| File | Topic |
|------|--------|
| [Makefile](Makefile) | `make help` — build, test, dev, Docker |
| [DEPLOYMENT.md](docs/DEPLOYMENT.md) | Env vars, local run, Docker, manual checks |
| [TESTING.md](docs/TESTING.md) | Unit, race, integration, e2e |

**E2E:** `make e2e` adds **`-v`** so you see per-test `PASS` and handler logs; `go test -tags=e2e` without **`-v`** only prints the final `ok` line (Go default).
