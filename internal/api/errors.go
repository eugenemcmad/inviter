package api

import (
	"errors"
	"net/http"

	"inviter/internal/domain"
)

// HTTPStatus maps domain errors to HTTP status; anything else → 500.
// ErrLimitReached uses 410 Gone (resource no longer available for this code), not 429,
// per the agreed API contract for exhausted invitations.
func HTTPStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrInvalidEmail):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvitationNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrLimitReached):
		return http.StatusGone
	case errors.Is(err, domain.ErrAlreadyRegistered):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
