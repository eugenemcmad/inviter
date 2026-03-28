package api

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"inviter/internal/domain"
)

// TestHTTPStatus_contract_duplicate_409_limit_410 documents the public contract: duplicate email
// for the same invitation maps to 409 Conflict; exhausted invitation maps to 410 Gone (see docs/DEPLOYMENT.md).
func TestHTTPStatus_contract_duplicate_409_limit_410(t *testing.T) {
	t.Parallel()
	t.Log("public contract: ErrAlreadyRegistered -> 409 Conflict, ErrLimitReached -> 410 Gone")
	if got := HTTPStatus(domain.ErrAlreadyRegistered); got != http.StatusConflict {
		t.Fatalf("ErrAlreadyRegistered -> %d want %d (409 Conflict)", got, http.StatusConflict)
	}
	if got := HTTPStatus(domain.ErrLimitReached); got != http.StatusGone {
		t.Fatalf("ErrLimitReached -> %d want %d (410 Gone)", got, http.StatusGone)
	}
}

func TestHTTPStatus(t *testing.T) {
	t.Parallel()

	base := []struct {
		name string
		err  error
		want int
	}{
		{"invalid email", domain.ErrInvalidEmail, http.StatusBadRequest},
		{"invitation not found", domain.ErrInvitationNotFound, http.StatusNotFound},
		{"limit reached", domain.ErrLimitReached, http.StatusGone},
		{"already registered", domain.ErrAlreadyRegistered, http.StatusConflict},
		{"opaque", errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tc := range base {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := HTTPStatus(tc.err); got != tc.want {
				t.Fatalf("got %d want %d for %v", got, tc.want, tc.err)
			}
		})
	}

	t.Run("wrapped domain errors", func(t *testing.T) {
		t.Parallel()
		wrapped := []struct {
			name string
			err  error
			want int
		}{
			{"wrap not found", fmt.Errorf("mongo: %w", domain.ErrInvitationNotFound), http.StatusNotFound},
			{"wrap conflict", fmt.Errorf("layer: %w", domain.ErrAlreadyRegistered), http.StatusConflict},
			{"wrap limit", fmt.Errorf("layer: %w", domain.ErrLimitReached), http.StatusGone},
		}
		for _, tc := range wrapped {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if got := HTTPStatus(tc.err); got != tc.want {
					t.Fatalf("got %d want %d", got, tc.want)
				}
			})
		}
	})
}
