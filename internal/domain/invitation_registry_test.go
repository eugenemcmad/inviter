package domain

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewInvitationRegistry_invalidMaxUses(t *testing.T) {
	t.Parallel()
	if _, err := NewInvitationRegistry(0); err == nil {
		t.Fatal("want error")
	}
	if _, err := NewInvitationRegistry(1001); err == nil {
		t.Fatal("want error")
	}
}

func TestInvitationRegistry_maxUses_boundary_one(t *testing.T) {
	t.Parallel()
	reg, err := NewInvitationRegistry(1)
	if err != nil {
		t.Fatal(err)
	}
	a := mustParseEmail(t, "a@example.com")
	b := mustParseEmail(t, "b@example.com")
	if err := reg.Register(a); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(b); err == nil || !errors.Is(err, ErrLimitReached) {
		t.Fatalf("second distinct email at maxUses=1: %v", err)
	}
	if reg.RegisteredCount() != 1 {
		t.Fatalf("count")
	}
}

func TestInvitationRegistry_maxUses_boundary_maxSpec(t *testing.T) {
	t.Parallel()
	reg, err := NewInvitationRegistry(InvitationMaxUsesMax)
	if err != nil {
		t.Fatal(err)
	}
	e1 := mustParseEmail(t, "first@example.com")
	e2 := mustParseEmail(t, "second@example.com")
	if err := reg.Register(e1); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(e2); err != nil {
		t.Fatal(err)
	}
	if reg.RegisteredCount() != 2 {
		t.Fatalf("count")
	}
}

func TestInvitationRegistry_Register_serial(t *testing.T) {
	t.Parallel()

	reg, err := NewInvitationRegistry(2)
	if err != nil {
		t.Fatal(err)
	}
	e1 := mustParseEmail(t, "a@example.com")
	e2 := mustParseEmail(t, "b@example.com")
	e3 := mustParseEmail(t, "c@example.com")

	if err := reg.Register(e1); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(e1); err == nil || !errors.Is(err, ErrAlreadyRegistered) {
		t.Fatalf("second same email: %v", err)
	}
	if err := reg.Register(e2); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(e3); err == nil || !errors.Is(err, ErrLimitReached) {
		t.Fatalf("over limit: %v", err)
	}
	if n := reg.RegisteredCount(); n != 2 {
		t.Fatalf("count: got %d want 2", n)
	}
}

// Concurrent registration against in-memory registry (no DB); complements repository integration races.
func TestInvitationRegistry_Concurrent_differentEmails_respectsMaxUses(t *testing.T) {
	t.Parallel()

	const (
		maxUses = 5
		workers = 10
	)
	reg, err := NewInvitationRegistry(maxUses)
	if err != nil {
		t.Fatal(err)
	}

	ns := time.Now().UnixNano()
	emails := make([]Email, workers)
	for i := range emails {
		e, err := ParseEmail(fmt.Sprintf("w%d-%d@example.com", i, ns))
		if err != nil {
			t.Fatal(err)
		}
		emails[i] = e
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	var okCount, limitCount atomic.Int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			<-start
			err := reg.Register(emails[i])
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, ErrLimitReached):
				limitCount.Add(1)
			default:
				panic(err)
			}
		}()
	}
	close(start)
	wg.Wait()

	t.Logf("Concurrent different emails: ok=%d limit=%d", okCount.Load(), limitCount.Load())
	if got := int(okCount.Load()); got != maxUses {
		t.Fatalf("successes: got %d want %d", got, maxUses)
	}
	if got := int(limitCount.Load()); got != workers-maxUses {
		t.Fatalf("limit reached: got %d want %d", got, workers-maxUses)
	}
	if got := reg.RegisteredCount(); got != maxUses {
		t.Fatalf("final count: got %d want %d", got, maxUses)
	}
}

func TestInvitationRegistry_Concurrent_sameEmail_onlyOneSuccess(t *testing.T) {
	t.Parallel()

	const workers = 30
	reg, err := NewInvitationRegistry(workers)
	if err != nil {
		t.Fatal(err)
	}
	email := mustParseEmail(t, "same@example.com")

	var wg sync.WaitGroup
	start := make(chan struct{})
	var okCount, dupCount atomic.Int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := reg.Register(email)
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, ErrAlreadyRegistered):
				dupCount.Add(1)
			default:
				panic(err)
			}
		}()
	}
	close(start)
	wg.Wait()

	t.Logf("Concurrent same email: ok=%d dup=%d", okCount.Load(), dupCount.Load())
	if got := int(okCount.Load()); got != 1 {
		t.Fatalf("successes: got %d want 1", got)
	}
	if got := int(dupCount.Load()); got != workers-1 {
		t.Fatalf("duplicates: got %d want %d", got, workers-1)
	}
	if got := reg.RegisteredCount(); got != 1 {
		t.Fatalf("final count: got %d want 1", got)
	}
}

func mustParseEmail(t *testing.T, s string) Email {
	t.Helper()
	e, err := ParseEmail(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
