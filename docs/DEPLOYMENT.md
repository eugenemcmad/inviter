# Deployment and manual testing

How to **configure** the app, **run** it locally or in Docker, and **call** the HTTP API (e.g. with curl).

## What you need

- **Go 1.24+** ([download](https://go.dev/dl/))
- **MongoDB** you can connect to, **or** **Docker** to run Mongo from this repo
- This repository cloned on your machine

By default the API listens on port **3000**. The repo includes **`config.json`** next to `go.mod` with local defaults (Mongo on **`127.0.0.1:27017`**, user **`mongo`**, password **`mongo`**, database **`inviter`**). You can override values with environment variables (below).

## Configuration

**1. `config.json` (main file)**

One JSON file beside `go.mod`. Fields: `http_addr`, `mongo_uri`, `mongo_db`. Defaults match a typical local Mongo started via Docker Compose.

**2. Environment variables (override the file)**

| Variable | Meaning | Default |
|----------|---------|---------|
| `MONGO_URI` | MongoDB connection string | From `config.json` if unset |
| `MONGO_DB` | Database name | `inviter` |
| `HTTP_ADDR` | Listen address, e.g. `:3000` or `127.0.0.1:3000` | `:3000` |
| `HTTP_PORT` | Port number only (`3000` → listen on `:3000`). Ignored if `HTTP_ADDR` is set. | — |
| `CONFIG_FILE` | Path to JSON config | `config.json` in the current working directory |

**Order:** the app loads `config.json` first, then applies environment variables. **Environment wins** over the file (handy for Docker/CI without editing JSON).

**`HTTP_ADDR` vs `HTTP_PORT`:** you can set either. If both are set, **`HTTP_ADDR`** wins.

## Swagger / OpenAPI

Optional browser documentation: open **`GET /swagger/index.html`** when the API is running (or **`GET /swagger`** — redirect). Files live under **`internal/api/swagger_static/`** (`swagger.yaml`).

## Run locally (recommended)

**One command** from the repo root — starts **MongoDB** in Docker, waits until it is **healthy**, runs **migrate** (indexes + seed), then starts the **API on your host** with `go run` (not the `app` Docker service):

```bash
make dev
```

You need **Docker** and **Compose v2.20+** (for `docker compose up --wait`). Mongo is on **`127.0.0.1:27017`**, same idea as **`config.json`**.

**Stop** Docker services: `make docker-down`.

**Ports**

| Port | What |
|------|------|
| **8081** | **Mongo Express** (Mongo UI) — started with `make dev` / `make dev-up`. Open http://127.0.0.1:8081/ — login **`mongo` / `mongo`** (see `docker-compose.yml`). |
| **3000** | **HTTP API** — with `make dev`, the API runs **on your machine** after migrate. Not the same as the `app` container unless you use full compose (below). |

If **8081** or **3000** fails: run `make dev`, check that nothing else uses those ports, and wait until the API has finished starting.

### Without `make dev`

1. Start Mongo (e.g. `docker compose up -d mongodb` and wait until **27017** answers).
2. Then:

```bash
make migrate
make run-api
```

Build binaries into `bin/`:

```bash
make build
```

## Run with Docker Compose (full stack)

1. Install [Docker](https://docs.docker.com/get-docker/) with Compose.
2. From the repo root:

```bash
make docker-build
make docker-up
```

| Service | URL | Notes |
|---------|-----|--------|
| API (`app`) | http://localhost:3000 | Needs **`make docker-build`** and **`make docker-up`**. |
| Mongo Express | http://localhost:8081 | Same Mongo; login **`mongo` / `mongo`**. Also used with **`make dev`**. |

The `app` container runs **`inviter-migrate`**, then **`inviter-api`** (`scripts/docker-entrypoint.sh`). **`make dev`** does **not** start `app` — it runs the API on the host on **:3000**. Do **not** run **`app`** and **`make dev`** together on the same port.

Stop: `make docker-down` or `docker compose down`. Mongo data may stay in the `mongo-data` volume until removed.

## Manual check with curl

After migrate, seed codes exist: `twitter-reg1`, `telegram-test`, `instagram-hello`.

Example — first registration:

```bash
curl -i -X POST "http://localhost:3000/api/v1/invitations/twitter-reg1" \
  -H "Content-Type: application/json" \
  -d "{\"Email\":\"test@example.com\"}"
```

You should get **HTTP 200** and an **empty** body.

**Typical outcomes**

| What you send | HTTP status |
|---------------|-------------|
| Valid JSON with `"Email"` and a new email | **200** |
| Same `code` + same email again | **409** |
| Valid new email but invitation is full | **410** |
| Unknown invitation code | **404** |
| `Content-Type` not `application/json` | **415** |
| Missing `"Email"`, bad JSON, or invalid email | **400** |

**Health:** `curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/health` → **200** (process up). **`GET /ready`** → **200** if Mongo is reachable, **503** if not.

**JetBrains HTTP Client:** **`api/tests.http`** with **`api/http-client.env.json`** (environment **dev**).

Automated tests: [TESTING.md](TESTING.md). All `make` targets: `make help` or the table at the top of [TESTING.md](TESTING.md).
