package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"inviter/internal/domain"
	"inviter/internal/service"
)

// mongoDBName returns an isolated database name per test so parallel Test funcs do not clobber each other.
func mongoDBName(t *testing.T) string {
	t.Helper()
	base := os.Getenv("MONGO_DB")
	suffix := strings.ReplaceAll(t.Name(), "/", "_")
	if base != "" {
		return base + "_" + suffix
	}
	return "inviter_it_" + suffix
}

// Run with MongoDB up, e.g.:
//
//	docker compose up mongodb -d
//	$env:MONGO_URI="mongodb://mongo:mongo@127.0.0.1:27017/?authSource=admin"
//	go test ./internal/repository -run Integration -v
func TestIntegration_RegisterFlow(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("set MONGO_URI to run integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbName := mongoDBName(t)

	repo, err := Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repo.Close(context.Background()) }()

	if err := repo.db.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.SeedInvitations(ctx); err != nil {
		t.Fatal(err)
	}

	svc := service.NewRegistration(repo)
	code := "twitter-reg1"
	email := mustParseEmail(t, fmt.Sprintf("it-%d@example.com", time.Now().UnixNano()))

	err = svc.Register(ctx, code, email)
	if err != nil {
		t.Fatalf("first register: %v", err)
	}
	err = svc.Register(ctx, code, email)
	if err == nil {
		t.Fatal("expected duplicate error")
	}
	if !errors.Is(err, domain.ErrAlreadyRegistered) {
		t.Fatalf("duplicate: want ErrAlreadyRegistered, got %v", err)
	}

	err = svc.Register(ctx, "no-such-code", mustParseEmail(t, "x@y.z"))
	if !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("unknown code: want ErrInvitationNotFound, got %v", err)
	}
}

// TestIntegration_ParallelLimit runs concurrent registrations against one invitation with maxUses=5;
// exactly 5 should succeed and 5 should get ErrLimitReached (different emails).
func TestIntegration_ParallelLimit(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("set MONGO_URI to run integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dbName := mongoDBName(t)

	repo, err := Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repo.Close(context.Background()) }()

	if err := repo.db.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}

	const (
		code    = "parallel-limit-invite"
		maxUses = 5
		workers = 10
	)
	_, err = repo.db.Collection(invitationsColl).InsertOne(ctx, bson.M{
		"code":      code,
		"maxUses":   maxUses,
		"usedCount": 0,
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := service.NewRegistration(repo)

	ns := time.Now().UnixNano()
	emails := make([]domain.Email, workers)
	for i := 0; i < workers; i++ {
		emails[i] = mustParseEmail(t, fmt.Sprintf("parallel-%d-%d@example.com", i, ns))
	}

	var okCount, limitCount atomic.Int32
	var errMu sync.Mutex
	var unexpected []error
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := svc.Register(ctx, code, emails[idx])
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, domain.ErrLimitReached):
				limitCount.Add(1)
			default:
				errMu.Lock()
				unexpected = append(unexpected, err)
				errMu.Unlock()
			}
		}(i)
	}
	wg.Wait()

	if got := okCount.Load(); got != maxUses {
		t.Fatalf("successes: got %d want %d", got, maxUses)
	}
	if got := limitCount.Load(); got != int32(workers-maxUses) {
		t.Fatalf("limit reached: got %d want %d", got, workers-maxUses)
	}
	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}
}

func mustParseEmail(t *testing.T, s string) domain.Email {
	t.Helper()
	e, err := domain.ParseEmail(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
