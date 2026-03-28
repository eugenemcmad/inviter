# Inviter - build and local automation.
#
# Prerequisites: Go 1.24+, GNU Make, Docker + Compose v2.20+ (for dev-up, test-all: docker compose up --wait).
# test-all / test-race use a nested $(MAKE) so MONGO_URI and CGO_ENABLED reach go test on POSIX and Windows.

GO  ?= go
BIN_DIR ?= bin
COMPOSE ?= docker compose
# Published Mongo URI for host-to-container tests (matches config.json local dev)
LOCAL_MONGO_URI ?= mongodb://mongo:mongo@127.0.0.1:27017/?authSource=admin

.DEFAULT_GOAL := help

.PHONY: help build clean test test-all test-race internal-test-with-mongo internal-test-race e2e coverage vet tidy migrate run run-api dev dev-up docker-build docker-up docker-down docker-logs

help: ## Print targets (default goal)
	@echo Inviter targets:
	@echo   make build          - binaries to $(BIN_DIR)/
	@echo   make clean          - remove $(BIN_DIR)/
	@echo   make test           - go test ./... (integration skipped if MONGO_URI unset)
	@echo   make test-all       - dev-up, migrate, full go test with MONGO_URI
	@echo   make test-race      - go test -race ./... (needs CGO + C compiler)
	@echo   make e2e            - go test -tags=e2e ./e2e/... -v
	@echo   make coverage       - coverage.out + go tool cover -func
	@echo   make vet            - go vet ./...
	@echo   make tidy           - go mod tidy
	@echo   make migrate        - run inviter-migrate (Mongo must be reachable)
	@echo   make run-api        - go run inviter-api
	@echo   make dev            - dev-up, migrate, API on host :3000
	@echo   make dev-up         - MongoDB + mongo-express (Docker), wait healthy
	@echo   make docker-build   - docker compose build
	@echo   make docker-up      - docker compose up -d
	@echo   make docker-down    - docker compose down
	@echo   make docker-logs    - docker compose logs -f app
	@echo   Overrides: GO BIN_DIR COMPOSE LOCAL_MONGO_URI

build: ## Build inviter-api and inviter-migrate into $(BIN_DIR)/
	$(GO) build -trimpath -o $(BIN_DIR)/inviter-api ./cmd/inviter-api
	$(GO) build -trimpath -o $(BIN_DIR)/inviter-migrate ./cmd/inviter-migrate

clean: ## Remove $(BIN_DIR)/
	@rm -rf "$(BIN_DIR)"

test: ## go test ./... -count=1
	$(GO) test ./... -count=1

dev-up: ## MongoDB + mongo-express in Docker (--wait until healthy)
	$(COMPOSE) up -d --wait mongodb mongo-express

test-all: dev-up ## dev-up, migrate, full test suite with MONGO_URI for integration tests
	$(GO) run ./cmd/inviter-migrate
	$(MAKE) --no-print-directory internal-test-with-mongo MONGO_URI="$(LOCAL_MONGO_URI)"

internal-test-with-mongo:
	$(GO) test ./... -count=1

test-race: ## go test -race ./... (requires CGO)
	$(MAKE) --no-print-directory internal-test-race CGO_ENABLED=1

internal-test-race:
	$(GO) test ./... -count=1 -race

e2e: ## E2E HTTP tests (testcontainers or E2E_BASE_URL + MONGO_URI)
	$(GO) test -tags=e2e ./e2e/... -count=1 -v

coverage: ## Write coverage.out and go tool cover -func
	$(GO) test ./... -count=1 -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -func=coverage.out

vet: ## go vet ./...
	$(GO) vet ./...

tidy: ## go mod tidy
	$(GO) mod tidy

migrate: ## Migrations + seed (Mongo reachable)
	$(GO) run ./cmd/inviter-migrate

run-api: ## HTTP API only (Mongo reachable)
	$(GO) run ./cmd/inviter-api

run: run-api ## Alias for run-api

dev: dev-up ## dev-up, migrate, then API on host :3000
	$(GO) run ./cmd/inviter-migrate
	$(GO) run ./cmd/inviter-api

docker-build: ## docker compose build
	$(COMPOSE) build

docker-up: ## docker compose up -d
	$(COMPOSE) up -d

docker-down: ## docker compose down
	$(COMPOSE) down

docker-logs: ## docker compose logs -f app
	$(COMPOSE) logs -f app
