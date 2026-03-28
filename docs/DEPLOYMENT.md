# Deployment and manual testing

## What you need

- **Go 1.24+** ([download](https://go.dev/dl/))
- **MongoDB** running somewhere you can reach, or **Docker** only to run Mongo
- This repository cloned locally

Default HTTP port is **3000**. **`config.json`** is committed with local-dev defaults (`mongo` / `mongo` on **`127.0.0.1:27017`**, database `inviter`). Override `mongo_uri` or use environment variables (below) if needed.

## Configuration

**1. `config.json` (primary)**

Single JSON file next to `go.mod`. Keys: `http_addr`, `mongo_uri`, `mongo_db`. Shipped defaults match a typical local Mongo with auth from `.env`/Compose examples.

**2. Environment variables (override the file)**

| Variable | Meaning | Default |
|----------|---------|---------|
| `MONGO_URI` | MongoDB connection string | From `config.json` if unset |
| `MONGO_DB` | Database name | `inviter` |
| `HTTP_ADDR` | Listen address (host:port), e.g. `:3000` or `127.0.0.1:3000` | `:3000` |
| `HTTP_PORT` | Port number only (e.g. `3000` → listen on `:3000`). Ignored if `HTTP_ADDR` is set. | — |
| `CONFIG_FILE` | Path to JSON config | `config.json` in the current working directory |

**Precedence:** JSON file first, then **environment wins** (Docker Compose and CI set `MONGO_URI` / etc. without editing the file).

**Naming vs `tech-spec.md` §12:** the assignment example uses `HTTP_PORT=3000`. This repo documents **`HTTP_ADDR`** (typical for Go) and also accepts **`HTTP_PORT`** so copy-paste from the spec works without edits.

See `.env.example` for env var names only.

## Swagger / OpenAPI

The assignment does not require Swagger/OpenAPI. This repo still ships it as a common way to document HTTP APIs: static files and **`swagger.yaml`** under **`internal/api/swagger_static/`**. Open **`GET /swagger/index.html`** in a browser (or follow the redirect from **`GET /swagger`**). The UI loads the spec from the same origin (`/swagger/swagger.yaml`).

## Run locally (recommended)

**One command** — starts the **MongoDB** service in Docker, waits until it is **healthy** (`docker compose up --wait`), then runs **migrate** and the **API** on your machine (not inside Docker):

```bash
make dev
```

Requires **Docker** and **Compose v2.20+** (for `--wait`). The DB is exposed on **`127.0.0.1:27017`**, matching **`config.json`**.

**Stop** containers when finished: `make docker-down`.

**Ports**

| Port | When it works |
|------|----------------|
| **8081** | **Mongo Express** — started together with Mongo by `make dev-up` / `make dev`. Open http://127.0.0.1:8081/ — basic auth **`mongo` / `mongo`** (see `ME_CONFIG_BASICAUTH_*` in `docker-compose.yml`). |
| **3000** | **HTTP API** — with `make dev`, the API runs **on the host** (`go run`) **after** migrate succeeds; wait until the process is listening. It is **not** the `app` Docker service unless you use full compose (below). |

If **8081** or **3000** refused connection: run `make dev` (or at least `make dev-up` for 8081), check nothing else uses those ports, and for **3000** wait for migrate + API startup logs.

On **Windows**, `make dev`, `make test-all`, and `make test-race` call **PowerShell** scripts under `scripts/` so **Ctrl+C** does not get stuck on cmd.exe’s “Terminate batch job (Y/N)?” prompt.

### Without `make dev` (manual)

1. Start Mongo yourself (e.g. `docker compose up -d mongodb` and wait until port **27017** accepts connections).
2. Then:

```bash
make migrate
make run-api
```

Build executables into `bin/`:

```bash
make build
```

## Run with Docker Compose

1. Install [Docker](https://docs.docker.com/get-docker/) with Compose.
2. From the repository root:

```bash
make docker-build
make docker-up
```

Same thing: `docker compose build` then `docker compose up -d`.

| Service | URL | Notes |
|---------|-----|--------|
| API (`app`) | http://localhost:3000 | `GET /health`, `GET /ready`, `GET /swagger/index.html` (Swagger UI), `POST /api/v1/invitations/{code}`. Needs **`make docker-build`** and **`make docker-up`** so the **`app`** image runs. |
| Mongo Express | http://localhost:8081 | Same MongoDB; login **`mongo` / `mongo`**. Also started by **`make dev`** / **`make dev-up`**. |

The `app` container runs **`inviter-migrate`** first, then **`inviter-api`** (`scripts/docker-entrypoint.sh`). **`make dev`** does not start `app` — it runs the API **on the host** on **:3000**; do not run **`app`** and **`make dev`** at the same time on port 3000.

Stop containers: `make docker-down` or `docker compose down`. Mongo data stays in the `mongo-data` volume until you remove it.

## Manual check with curl

After migrations, the database contains seed invitation codes: `twitter-reg1`, `telegram-test`, `instagram-hello`.

Example — first registration for an email:

```bash
curl -i -X POST "http://localhost:3000/api/v1/invitations/twitter-reg1" \
  -H "Content-Type: application/json" \
  -d "{\"Email\":\"test@example.com\"}"
```

You should get **HTTP 200** and an empty body.

**Typical outcomes**

| What you send | HTTP status |
|---------------|-------------|
| Valid JSON with `"Email"` and a new email | **200** |
| Same `code` + same email again | **409** |
| Valid new email but invitation has no remaining uses | **410** |
| Invitation code that does not exist | **404** |
| `Content-Type` not `application/json` | **415** |
| Missing `"Email"` key, bad JSON, or invalid email | **400** |

**Health:** `curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/health` → **200** (process up). **`GET /ready`** → **200** if MongoDB is reachable, **503** otherwise (readiness).

**JetBrains HTTP Client (GoLand / IDEA):** **`api/tests.http`** — named requests, `{{host}}` from **`api/http-client.env.json`** (environment **dev**).

For automated tests see [TESTING.md](TESTING.md).
