package domain

import "errors"

// Sentinel errors for registration flows; mapped to HTTP status codes in package api (HTTPStatus).
var (
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrLimitReached       = errors.New("invitation usage limit reached")
	ErrAlreadyRegistered  = errors.New("email already registered for this invitation")
	ErrInvalidEmail       = errors.New("invalid email address")
)
