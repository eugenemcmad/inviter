package domain

import "errors"

var (
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrLimitReached       = errors.New("invitation usage limit reached")
	ErrAlreadyRegistered  = errors.New("email already registered for this invitation")
	ErrInvalidEmail       = errors.New("invalid email address")
)
