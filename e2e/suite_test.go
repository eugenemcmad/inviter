//go:build e2e

// Package e2e is black-box HTTP tests: TestMain starts Mongo (testcontainers or MONGO_URI) and an API
// (httptest or E2E_BASE_URL). Run: go test -tags=e2e ./e2e -v — see docs/TESTING.md.
package e2e

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	tcmongodb "github.com/testcontainers/testcontainers-go/modules/mongodb"

	"inviter/internal/api"
	"inviter/internal/repository"
	"inviter/internal/service"
)

// suiteBaseURL is set in TestMain: either httptest (testcontainers) or E2E_BASE_URL (external API).
var suiteBaseURL string

// suiteLimitCode is a single-use invitation for limit-vs-duplicate tests.
var suiteLimitCode string

func TestMain(m *testing.M) {
	// Per-test names, PASS lines, and slog output from handlers are only shown when
	// the test binary runs with -test.v (i.e. `go test -v ...`). See `go help test`.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if u := strings.TrimSpace(os.Getenv("E2E_BASE_URL")); u != "" {
		os.Exit(runAgainstExternalAPI(m, u))
	}
	os.Exit(runWithTestcontainers(m))
}

func runAgainstExternalAPI(m *testing.M, base string) int {
	ctx := context.Background()
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		fmt.Fprintln(os.Stderr, "e2e: E2E_BASE_URL is set but MONGO_URI is required to seed the same DB the API uses")
		return 1
	}
	dbName := os.Getenv("MONGO_DB")
	if dbName == "" {
		dbName = "inviter"
	}
	repo, err := repository.Connect(ctx, uri, dbName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: connect Mongo: %v\n", err)
		return 1
	}
	defer func() { _ = repo.Close(context.Background()) }()

	if err := prepareDB(ctx, repo); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: prepare DB: %v\n", err)
		return 1
	}
	suiteBaseURL = strings.TrimRight(base, "/")
	slog.Info("e2e suite ready", "mode", "external_api", "base", suiteBaseURL, "db", dbName)
	return m.Run()
}

func runWithTestcontainers(m *testing.M) int {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	mongoC, err := tcmongodb.Run(ctx, "mongo:7")
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: testcontainers mongo: %v (is Docker running?)\n", err)
		return 1
	}
	defer func() {
		termCtx, c := context.WithTimeout(context.Background(), 30*time.Second)
		defer c()
		_ = mongoC.Terminate(termCtx)
	}()

	uri, err := mongoC.ConnectionString(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: connection string: %v\n", err)
		return 1
	}

	dbName := fmt.Sprintf("inviter_e2e_%d", time.Now().UnixNano())
	repo, err := repository.Connect(ctx, uri, dbName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: connect Mongo: %v\n", err)
		return 1
	}
	defer func() { _ = repo.Close(context.Background()) }()

	if err := prepareDB(ctx, repo); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: prepare DB: %v\n", err)
		return 1
	}

	srv := httptest.NewServer(newE2ERouter(repo))
	defer srv.Close()
	suiteBaseURL = srv.URL
	slog.Info("e2e suite ready", "mode", "testcontainers", "base", suiteBaseURL, "db", dbName)

	return m.Run()
}

// prepareDB matches production migrate intent: indexes, seed codes, plus a one-use invite for 410 tests.
func prepareDB(ctx context.Context, repo *repository.Mongo) error {
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := repo.SeedInvitations(ctx); err != nil {
		return err
	}
	suiteLimitCode = fmt.Sprintf("e2e-limit-%d", time.Now().UnixNano())
	return repo.ReplaceInvitation(ctx, suiteLimitCode, 1, 0)
}

func newE2ERouter(repo *repository.Mongo) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(api.RequestLogger)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	svc := service.NewRegistration(repo)
	h := &api.Handler{Svc: svc}
	api.RegisterRoutes(r, h, repo)
	return r
}
