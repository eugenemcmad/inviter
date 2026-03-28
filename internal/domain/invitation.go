package domain

import "errors"

// Bounds for invitation maxUses (functional requirement: 1 <= N <= 1000).
const (
	InvitationMaxUsesMin = 1
	InvitationMaxUsesMax = 1000
)

var ErrInvalidMaxUses = errors.New("maxUses out of allowed range")

// ValidateMaxUses returns nil if n is within [InvitationMaxUsesMin, InvitationMaxUsesMax].
func ValidateMaxUses(n int) error {
	if n < InvitationMaxUsesMin || n > InvitationMaxUsesMax {
		return ErrInvalidMaxUses
	}
	return nil
}
