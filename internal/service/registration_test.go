package service

import (
	"context"
	"errors"
	"testing"

	"inviter/internal/domain"
)

// mockRepo implements repository methods for unit tests — no Mongo; exercises Registration control flow and rollback.
type mockRepo struct {
	has           bool
	hasErr        error
	reserveErr    error
	rollbackErr   error
	insertErr     error
	rollbackCalls int
}

func (m *mockRepo) HasRegistration(ctx context.Context, code, email string) (bool, error) {
	return m.has, m.hasErr
}

func (m *mockRepo) ReserveSlot(ctx context.Context, code string) error {
	return m.reserveErr
}

func (m *mockRepo) RollbackReservation(ctx context.Context, code string) error {
	m.rollbackCalls++
	return m.rollbackErr
}

func (m *mockRepo) InsertRegistration(ctx context.Context, code, email string) error {
	return m.insertErr
}

func mustParseEmail(t *testing.T, s string) domain.Email {
	t.Helper()
	e, err := domain.ParseEmail(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestRegistration_Register_success(t *testing.T) {
	t.Parallel()
	m := &mockRepo{}
	s := NewRegistration(m)
	err := s.Register(context.Background(), "invite-1", mustParseEmail(t, "ok@example.com"))
	if err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	if m.rollbackCalls != 0 {
		t.Fatalf("rollbackCalls = %d", m.rollbackCalls)
	}
}

func TestRegistration_Register_hasRegistration_error(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("mongo timeout")
	s := NewRegistration(&mockRepo{hasErr: dbErr})
	err := s.Register(context.Background(), "c", mustParseEmail(t, "a@b.co"))
	if !errors.Is(err, dbErr) {
		t.Fatalf("want wrapped db error, got %v", err)
	}
}

func TestRegistration_Register_reserve_error(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("write concern")
	s := NewRegistration(&mockRepo{reserveErr: dbErr})
	err := s.Register(context.Background(), "c", mustParseEmail(t, "a@b.co"))
	if !errors.Is(err, dbErr) {
		t.Fatalf("got %v", err)
	}
}

func TestRegistration_Register_insert_error_not_duplicate(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("disk full")
	m := &mockRepo{insertErr: dbErr}
	s := NewRegistration(m)
	err := s.Register(context.Background(), "c", mustParseEmail(t, "a@b.co"))
	if !errors.Is(err, dbErr) {
		t.Fatalf("got %v", err)
	}
	if m.rollbackCalls != 1 {
		t.Fatalf("rollbackCalls = %d", m.rollbackCalls)
	}
}

func TestRegistration_Register_domain_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		repo    *mockRepo
		wantErr error
	}{
		{
			name:    "duplicate early",
			repo:    &mockRepo{has: true},
			wantErr: domain.ErrAlreadyRegistered,
		},
		{
			name:    "not found",
			repo:    &mockRepo{reserveErr: domain.ErrInvitationNotFound},
			wantErr: domain.ErrInvitationNotFound,
		},
		{
			name:    "limit",
			repo:    &mockRepo{reserveErr: domain.ErrLimitReached},
			wantErr: domain.ErrLimitReached,
		},
		{
			name:    "insert duplicate",
			repo:    &mockRepo{insertErr: domain.ErrAlreadyRegistered},
			wantErr: domain.ErrAlreadyRegistered,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := NewRegistration(tt.repo)
			err := s.Register(context.Background(), "code", mustParseEmail(t, "u@example.com"))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRegistration_Register_insertDuplicate_rollback(t *testing.T) {
	t.Parallel()
	m := &mockRepo{insertErr: domain.ErrAlreadyRegistered}
	s := NewRegistration(m)
	err := s.Register(context.Background(), "c", mustParseEmail(t, "a@b.co"))
	if !errors.Is(err, domain.ErrAlreadyRegistered) {
		t.Fatalf("got %v", err)
	}
	if m.rollbackCalls != 1 {
		t.Fatalf("rollback calls = %d", m.rollbackCalls)
	}
}

func TestRegistration_Register_rollbackFailure_stillConflict(t *testing.T) {
	t.Parallel()
	m := &mockRepo{
		insertErr:   domain.ErrAlreadyRegistered,
		rollbackErr: errors.New("rollback failed"),
	}
	s := NewRegistration(m)
	err := s.Register(context.Background(), "c", mustParseEmail(t, "a@b.co"))
	if !errors.Is(err, domain.ErrAlreadyRegistered) {
		t.Fatalf("got %v", err)
	}
	if m.rollbackCalls != 1 {
		t.Fatalf("rollback calls = %d", m.rollbackCalls)
	}
}
