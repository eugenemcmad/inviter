# Testing

## Makefile targets (summary)

| Target | What it runs |
|--------|----------------|
| `make test` | `go test ./...` — integration tests **skip** if `MONGO_URI` is unset |
| `make test-all` | Docker Mongo + mongo-express, migrate, then full `go test` with `MONGO_URI` |
| `make test-race` | `go test -race ./...` — needs **CGO** and a C compiler |
| `make e2e` | `go test -tags=e2e ./e2e/... -v` (testcontainers Mongo by default) |
| `make coverage` | `coverage.out` + `go tool cover -func` |
| `make vet` | `go vet ./...` |

Override Mongo for `test-all`: `make test-all LOCAL_MONGO_URI=...`

## Full suite with MongoDB (one command)

Starts Mongo in Docker (wait until healthy), runs migrate, then **`go test ./...`** with **`MONGO_URI`** so integration tests run:

```bash
make test-all
```

Requires **Docker** and **Compose v2.20+**. See the table above for `LOCAL_MONGO_URI`.

## Unit tests only

```bash
make test
```

or:

```bash
go test ./... -count=1
```

Without the `e2e` build tag, the `e2e` package does not run real tests — so the command above does **not** run E2E.

**Concurrency (rules only, no DB):** `internal/domain` tests **`InvitationRegistry`** — in-memory model of limits (same rules as production). See **`invitation_registry_test.go`**. Optional: `go test -race ./internal/domain/...` if CGO works.

## Race detector

```bash
make test-race
```

Needs **CGO** and a C compiler on `PATH`. If it fails, use `make test` without `-race`.

## Coverage

```bash
make coverage
```

## Integration tests (MongoDB)

Under `internal/repository`, tests whose names contain **`Integration`** need **`MONGO_URI`**. If unset, they are **skipped**. Each test uses its own database name.

Example:

```bash
export MONGO_URI='mongodb://mongo:mongo@127.0.0.1:27017/?authSource=admin'
go test ./internal/repository -run Integration -v -count=1
```

Coverage includes: success, unknown code, concurrent load up to limit **N** (`TestIntegration_ParallelLimit`), concurrent same email (`TestIntegration_ParallelSameEmail`), last-slot race (`TestIntegration_ParallelLastSlotRace` — needs real Mongo).

## E2E (HTTP)

**Build tag:** `e2e`. By default the suite starts Mongo in Docker (**testcontainers**), prepares the DB, serves the same HTTP stack as production on **`httptest.Server`**, and runs requests — no manual `make dev` unless you use `E2E_BASE_URL`.

```bash
go test -v -tags=e2e ./e2e/... -count=1
# or (Makefile adds -v):
make e2e
```

### What the e2e suite does (short)

1. **`TestMain`:** default — start **MongoDB 7** in Docker (testcontainers), connect. Optional — if **`E2E_BASE_URL`** is set, skip testcontainers; use **`MONGO_URI`** and seed the DB your API uses (**`MONGO_DB`**, default `inviter`).
2. **DB prep:** indexes, seed invitations, plus a one-slot invite for the “limit → 410” case.
3. **HTTP:** same chi setup as **`cmd/inviter-api`**; **`httptest.Server`** for a real TCP port.
4. **Tests:** `GET /health`, `GET /ready`, `POST /api/v1/invitations/{code}` — check status codes and empty body where needed.
5. **Teardown:** close server and Mongo.

**Why not mongo-express in e2e:** only Mongo + HTTP are needed; a browser UI would not help these checks.

**Verbose:** use **`go test -v`** or **`make e2e`**. Without **`-v`**, you may only see `ok inviter/e2e …` — tests still ran.

**Requires:** Docker. First run may pull `mongo:7` and testcontainers images.

### Why testcontainers instead of Compose in tests?

| | Docker Compose | Testcontainers |
|---|----------------|----------------|
| Role here | Local dev (`make dev`) | E2E from `go test` |
| Lifecycle | Makefile / you | Start Mongo → test → stop |

### Optional: external API

Set **`E2E_BASE_URL`** (e.g. `http://127.0.0.1:3000`). Then **`MONGO_URI`** is **required** to seed the same DB. **`MONGO_DB`** defaults to `inviter`. Testcontainers is off.

### HTTP status contract (code ↔ docs)

- **`internal/api/errors_test.go`** — domain errors → HTTP; **`TestHTTPStatus_contract_duplicate_409_limit_410`** locks **409** / **410** (same as **`internal/api/errors.go`** and DEPLOYMENT tables).
- **`handler_test.go`** — empty body on success.

---

Manual requests in the IDE: **`api/tests.http`** + **`api/http-client.env.json`**.

[README.md](../README.md) · [DEPLOYMENT.md](DEPLOYMENT.md)
