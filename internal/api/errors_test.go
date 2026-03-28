package api

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"inviter/internal/domain"
)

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
