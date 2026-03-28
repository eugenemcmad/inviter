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
	"inviter/internal/model"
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

// skipWithoutMongo skips when MONGO_URI is unset so `go test ./...` stays hermetic (see docs/TESTING.md).
func skipWithoutMongo(t *testing.T) {
	t.Helper()
	if os.Getenv("MONGO_URI") == "" {
		t.Skip("set MONGO_URI (see docs/TESTING.md — Integration tests)")
	}
}

// RegisterFlow: success, duplicate email, unknown invitation — exercises indexes and domain errors on real MongoDB.
func TestIntegration_RegisterFlow(t *testing.T) {
	skipWithoutMongo(t)
	uri := os.Getenv("MONGO_URI")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbName := mongoDBName(t)
	t.Logf("database=%s", dbName)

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

// ParallelLimit: many distinct emails race for the same invitation; successes == maxUses, rest ErrLimitReached.
func TestIntegration_ParallelLimit(t *testing.T) {
	skipWithoutMongo(t)
	uri := os.Getenv("MONGO_URI")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dbName := mongoDBName(t)
	t.Logf("database=%s", dbName)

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
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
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
	close(start)
	wg.Wait()

	t.Logf("ParallelLimit: ok=%d limit=%d", okCount.Load(), limitCount.Load())
	if got := int(okCount.Load()); got != maxUses {
		t.Fatalf("successes: got %d want %d", got, maxUses)
	}
	if got := int(limitCount.Load()); got != workers-maxUses {
		t.Fatalf("limit reached: got %d want %d", got, workers-maxUses)
	}
	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}
}

// ParallelSameEmail: same email from many goroutines — one success, rest duplicate; usedCount stays 1.
func TestIntegration_ParallelSameEmail(t *testing.T) {
	skipWithoutMongo(t)
	uri := os.Getenv("MONGO_URI")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dbName := mongoDBName(t)
	t.Logf("database=%s", dbName)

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
		code    = "same-email-race"
		maxUses = 50
		workers = 20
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
	email := mustParseEmail(t, fmt.Sprintf("same-%d@example.com", time.Now().UnixNano()))

	var wg sync.WaitGroup
	start := make(chan struct{})
	var okCount, dupCount atomic.Int32
	var errMu sync.Mutex
	var unexpected []error

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := svc.Register(ctx, code, email)
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, domain.ErrAlreadyRegistered):
				dupCount.Add(1)
			default:
				errMu.Lock()
				unexpected = append(unexpected, err)
				errMu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	t.Logf("ParallelSameEmail: ok=%d dup=%d", okCount.Load(), dupCount.Load())
	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}

	if got := int(okCount.Load()); got != 1 {
		t.Fatalf("successes: got %d want 1", got)
	}
	if got := int(dupCount.Load()); got != workers-1 {
		t.Fatalf("duplicates: got %d want %d", got, workers-1)
	}

	var inv model.Invitation
	if err := repo.db.Collection(invitationsColl).FindOne(ctx, bson.M{"code": code}).Decode(&inv); err != nil {
		t.Fatal(err)
	}
	if inv.UsedCount != 1 {
		t.Fatalf("usedCount: got %d want 1", inv.UsedCount)
	}
}

// ParallelLastSlotRace: usedCount == maxUses-1; many workers fight for the last slot.
// Integration-only: mocks cannot combine atomic reserve, unique index, and rollback like Mongo does.
func TestIntegration_ParallelLastSlotRace(t *testing.T) {
	skipWithoutMongo(t)
	uri := os.Getenv("MONGO_URI")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dbName := mongoDBName(t)
	t.Logf("database=%s", dbName)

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
		code    = "last-slot-race"
		maxUses = 5
		workers = 10
	)
	_, err = repo.db.Collection(invitationsColl).InsertOne(ctx, bson.M{
		"code":      code,
		"maxUses":   maxUses,
		"usedCount": maxUses - 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := service.NewRegistration(repo)
	ns := time.Now().UnixNano()
	emails := make([]domain.Email, workers)
	for i := range emails {
		emails[i] = mustParseEmail(t, fmt.Sprintf("lastslot-%d-%d@example.com", i, ns))
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	var okCount, limitCount atomic.Int32
	var errMu sync.Mutex
	var unexpected []error

	for i := 0; i < workers; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			<-start
			err := svc.Register(ctx, code, emails[i])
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
		}()
	}
	close(start)
	wg.Wait()

	t.Logf("ParallelLastSlot: ok=%d limit=%d", okCount.Load(), limitCount.Load())
	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}

	if got := int(okCount.Load()); got != 1 {
		t.Fatalf("successes: got %d want 1", got)
	}
	if got := int(limitCount.Load()); got != workers-1 {
		t.Fatalf("limit reached: got %d want %d", got, workers-1)
	}

	var inv model.Invitation
	if err := repo.db.Collection(invitationsColl).FindOne(ctx, bson.M{"code": code}).Decode(&inv); err != nil {
		t.Fatal(err)
	}
	if inv.UsedCount != maxUses {
		t.Fatalf("usedCount: got %d want %d", inv.UsedCount, maxUses)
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
