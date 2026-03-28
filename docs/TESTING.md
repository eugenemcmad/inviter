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

**Concurrency (business rules, no DB):** `internal/domain` tests **`InvitationRegistry`** — pure in-memory model of the invitation limits (same invariants the service enforces via Mongo). Concurrent cases live in **`invitation_registry_test.go`**. Run **`go test -race ./internal/domain/...`** when CGO is available.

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

Build tag: **`e2e`**. By default the suite **starts MongoDB in Docker via testcontainers**, runs migrate/seed into an isolated DB name, serves the **same** chi stack as production on **`httptest.Server`** (real HTTP over TCP), and runs assertions — **no** manual `make dev` or `E2E_BASE_URL`.

```bash
go test -v -tags=e2e ./e2e/... -count=1
# or (same: Makefile passes -v)
make e2e
```

### What the e2e suite does (high level)

1. **`TestMain`** chooses a mode:
   - **Default:** start **MongoDB 7** in Docker via **testcontainers**, wait until ready, read connection string.
   - **Optional:** if **`E2E_BASE_URL`** is set, skip testcontainers; connect to **`MONGO_URI`** and seed the DB your external API uses (same **`MONGO_DB`** as the process, default `inviter`).

2. **Database prep** (`prepareDB`, same as migrate intent):
   - **`EnsureIndexes`** (unique `code`, unique `(invitationCode, email)`).
   - **`SeedInvitations`** (three seed codes from the spec).
   - Create a **one-slot** invitation (`maxUses = 1`) with a unique code for the “limit exhausted → 410” case.

3. **HTTP stack** (default mode only):
   - Wire **`chi`** like **`cmd/inviter-api`**: `RequestID`, `RequestLogger`, `RealIP`, `Recoverer`, then **`RegisterRoutes`** with **`Registration`** service and **`Pinger`** = same Mongo repo.
   - Listen with **`httptest.Server`** (real HTTP over TCP to `localhost`); store base URL in **`suiteBaseURL`**.

4. **Tests** run the **`net/http` client** against that base URL: **`GET /health`**, **`GET /ready`**, **`POST /api/v1/invitations/{code}`** with various bodies — assert status codes and empty body where required.

5. **Teardown:** test binary exits → **`httptest`** closes, Mongo client disconnects, testcontainers **terminates** the Mongo container (default mode).

**Why not mongo-express (or any Mongo UI) here:** E2E only needs a running MongoDB the app can reach. A web UI (e.g. **mongo-express** from `docker-compose.yml`) would add another image, port, and startup time but would not help these HTTP checks—they assert status codes and bodies, not collections in a browser—so the harness does not start it.

**Important:** the `testing` package **does not** print subtest output, `PASS` lines, or stdout from handlers on success unless the test binary runs with **`-test.v`**. So use **`go test -v ...`** (or **`make e2e`**, which adds `-v`). Without `-v` you only see one line: `ok inviter/e2e …` — the tests still ran; logs and `--- PASS` are hidden by design.

**Requires:** Docker available to the test process (Docker Desktop on Windows). First run may pull `mongo:7` and `testcontainers/ryuk`.

### Why testcontainers instead of Compose in tests?

| | **Docker Compose** | **Testcontainers** |
|---|-------------------|-------------------|
| Role here | Local dev (`make dev`, full stack) | Automated e2e from `go test` |
| Lifecycle | Manual / Makefile | Programmatic: start Mongo → test → tear down |
| CI | Needs compose file + wait scripts | Same Go test as locally, one dependency (Docker) |

Compose stays the right tool for **human** workflows; testcontainers fits **fully automated** e2e without a second terminal.

### Optional: external API

To hit an **already running** API (debugging), set **`E2E_BASE_URL`** (e.g. `http://127.0.0.1:3000`). Then **`MONGO_URI`** is **required** so the harness can seed the **same** database the API uses; **`MONGO_DB`** defaults to `inviter`. Testcontainers is **not** started in this mode.

---

Manual requests in the IDE: **`api/tests.http`** (JetBrains HTTP Client) + **`api/http-client.env.json`**.

[README.md](../README.md) · [DEPLOYMENT.md](DEPLOYMENT.md)
