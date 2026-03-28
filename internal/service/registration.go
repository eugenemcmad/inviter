package service

import (
	"context"
	"errors"
	"log/slog"

	"inviter/internal/domain"
	"inviter/internal/logging"
)

// RegistrationRepo is the persistence port for one registration use case.
// Intended call order: HasRegistration → ReserveSlot → InsertRegistration; if InsertRegistration
// fails after ReserveSlot, RollbackReservation must undo the slot increment.
type RegistrationRepo interface {
	HasRegistration(ctx context.Context, code, email string) (bool, error)
	ReserveSlot(ctx context.Context, code string) error
	RollbackReservation(ctx context.Context, code string) error
	InsertRegistration(ctx context.Context, code, email string) error
}

type Registration struct {
	repo RegistrationRepo
}

func NewRegistration(repo RegistrationRepo) *Registration {
	return &Registration{repo: repo}
}

// Register persists a signup: checks duplicate email, reserves one slot on the invitation,
// then inserts the registration row. If insert fails after a successful reserve, it rolls back usedCount.
// Concurrent duplicate inserts still hit the unique index and surface ErrAlreadyRegistered.
func (s *Registration) Register(ctx context.Context, code string, email domain.Email) error {
	emailStr := email.String()

	ok, err := s.repo.HasRegistration(ctx, code, emailStr)
	if err != nil {
		return err
	}
	if ok {
		return domain.ErrAlreadyRegistered
	}

	if err := s.repo.ReserveSlot(ctx, code); err != nil {
		return err
	}

	if err := s.repo.InsertRegistration(ctx, code, emailStr); err != nil {
		if rbErr := s.repo.RollbackReservation(ctx, code); rbErr != nil {
			logging.FromContext(ctx).Error("rollback after failed insert",
				slog.String("invitation_code", code),
				slog.Any("insert_err", err),
				slog.Any("rollback_err", rbErr),
			)
		}
		if errors.Is(err, domain.ErrAlreadyRegistered) {
			return domain.ErrAlreadyRegistered
		}
		return err
	}
	return nil
}
