# Inviter — build and run automation.
# Requires: Go 1.24+, make; Docker + Compose v2.20+ for dev/test-all (docker compose up --wait).

.PHONY: help build clean test test-all test-race e2e vet tidy migrate run run-api dev dev-up docker-build docker-up docker-down docker-logs coverage

GO       ?= go
BIN_DIR  ?= bin
COMPOSE  ?= docker compose
# Same URI as config.json (host connects to published port)
LOCAL_MONGO_URI ?= mongodb://mongo:mongo@127.0.0.1:27017/?authSource=admin
.DEFAULT_GOAL := help

help: ## Show targets
	@echo Targets:
	@echo   make build          - build binaries into $(BIN_DIR)/
	@echo   make clean          - remove $(BIN_DIR)/
	@echo   make test           - go test ./... (integration skips if no Mongo)
	@echo   make test-all       - start Mongo in Docker, migrate, full test ./...
	@echo   make test-race      - go test -race ./...
	@echo   make e2e            - e2e HTTP tests (E2E_BASE_URL; optional MONGO_URI)
	@echo   make vet            - go vet ./...
	@echo   make tidy           - go mod tidy
	@echo   make coverage       - coverage.out and go tool cover -func
	@echo   make migrate        - migrations and seed (needs Mongo reachable)
	@echo   make run-api        - HTTP API only
	@echo   make dev            - MongoDB + mongo-express (Docker), migrate, API on host :3000
	@echo   make dev-up         - MongoDB + mongo-express in Docker, wait until healthy
	@echo   make docker-build   - docker compose build
	@echo   make docker-up      - docker compose up -d
	@echo   make docker-down    - docker compose down
	@echo   make docker-logs    - app service logs
	@echo   Overrides: GO, BIN_DIR, COMPOSE, LOCAL_MONGO_URI

build: ## Build binaries into $(BIN_DIR)/
	$(GO) build -trimpath -o $(BIN_DIR)/inviter-api ./cmd/inviter-api
	$(GO) build -trimpath -o $(BIN_DIR)/inviter-migrate ./cmd/inviter-migrate

ifeq ($(OS),Windows_NT)
clean: ## Remove $(BIN_DIR)/
	@$(COMSPEC) /C if exist "$(BIN_DIR)" rmdir /S /Q "$(BIN_DIR)"
else
clean: ## Remove $(BIN_DIR)/
	@rm -rf "$(BIN_DIR)"
endif

test: ## go test ./...
	$(GO) test ./... -count=1

dev-up: ## Start MongoDB + mongo-express in Docker and wait until healthy
	$(COMPOSE) up -d --wait mongodb mongo-express

ifeq ($(OS),Windows_NT)
test-all: dev-up ## MongoDB (Docker) + migrate + go test with MONGO_URI
	$(GO) run ./cmd/inviter-migrate
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-all.ps1 -MongoUri "$(LOCAL_MONGO_URI)"
else
test-all: dev-up
	$(GO) run ./cmd/inviter-migrate
	MONGO_URI=$(LOCAL_MONGO_URI) $(GO) test ./... -count=1
endif

ifeq ($(OS),Windows_NT)
test-race: ## go test -race ./... (requires CGO)
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-race.ps1
else
test-race: ## go test -race ./... (requires CGO)
	CGO_ENABLED=1 $(GO) test ./... -count=1 -race
endif

e2e: ## HTTP e2e (testcontainers Mongo + httptest API); optional E2E_BASE_URL+MONGO_URI for external API
	$(GO) test -tags=e2e ./e2e/... -count=1 -v

vet: ## go vet ./...
	$(GO) vet ./...

tidy: ## go mod tidy
	$(GO) mod tidy

coverage: ## Write coverage.out and run go tool cover -func
	$(GO) test ./... -count=1 -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -func=coverage.out

migrate: ## Run migrations and seed (needs Mongo reachable)
	$(GO) run ./cmd/inviter-migrate

run-api: ## HTTP API only (needs Mongo reachable)
	$(GO) run ./cmd/inviter-api

run: run-api ## Alias for run-api

# Single recipe so `dev` is always defined the same way (some environments omit OS=Windows_NT for ifeq).
# If Ctrl+C under cmd leaves a stuck process on Windows, use: powershell -File scripts/dev.ps1
dev: dev-up ## Start Mongo (Docker), migrate, then API on the host :3000
	$(GO) run ./cmd/inviter-migrate
	$(GO) run ./cmd/inviter-api

docker-build: ## docker compose build
	$(COMPOSE) build

docker-up: ## docker compose up -d
	$(COMPOSE) up -d

docker-down: ## docker compose down
	$(COMPOSE) down

docker-logs: ## Follow logs for app service
	$(COMPOSE) logs -f app
