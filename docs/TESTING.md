# Testing

## Full suite with MongoDB (one command)

Starts **MongoDB** in Docker (wait until healthy), runs **migrate**, then **`go test ./...`** with **`MONGO_URI`** set so integration tests run:

```bash
make test-all
```

Requires **Docker** and **Compose v2.20+**. Override the URI if needed: `make test-all LOCAL_MONGO_URI=...`

## Unit tests only

```bash
make test
```

or:

```bash
go test ./... -count=1
```

The `e2e` package is a no-op without the `e2e` build tag (stub only), so the command above does not run E2E tests.

## Race detector

```bash
make test-race
```

Requires **CGO**. On Windows you usually need a C toolchain on `PATH`. If it fails, run `make test` or run race tests on Linux/macOS.

## Coverage

```bash
make coverage
```

## Integration tests (MongoDB)

Under `internal/repository`, tests whose names contain **`Integration`** need **`MONGO_URI`**. If it is unset, those tests are **skipped**. Each test uses its own database name so tests do not step on each other.

PowerShell example:

```powershell
$env:MONGO_URI="mongodb://mongo:mongo@127.0.0.1:27017/?authSource=admin"
go test ./internal/repository -run Integration -v -count=1
```

They cover: success path, unknown code, concurrent use up to limit **N**.

## E2E (HTTP)

Runs against a **running** API (real process, real network).

```bash
make e2e
```

Build tag: **`e2e`**. Checks HTTP status and empty body.

| Variable | Role |
|----------|------|
| **`E2E_BASE_URL`** | Base URL, e.g. `http://127.0.0.1:3000`. Required — without it, E2E tests **skip**. |
| **`MONGO_URI`** | Optional. If set together with `E2E_BASE_URL`, the test harness runs indexes + seed (same as `inviter-migrate`) into **`MONGO_DB`** (default `inviter`). Must match the DB your API uses. |
| **`MONGO_DB`** | Database name (default `inviter`). |

Typical workflow: start Mongo and the API (`make dev` or Docker), set `E2E_BASE_URL`, add `MONGO_URI` if you want the harness to seed.

---

Manual requests in the IDE: **`api/tests.http`** (JetBrains HTTP Client) + **`api/http-client.env.json`**.

[README.md](../README.md) · [DEPLOYMENT.md](DEPLOYMENT.md)
