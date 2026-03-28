package domain

import "sync"

// InvitationRegistry is the pure business model for one invitation code: at most maxUses
// distinct registrations, each email at most once. It knows nothing about databases or HTTP.
// The Mongo-backed service implements the same user-visible rules using ReserveSlot + registrations
// (two-phase) plus rollback on duplicate insert; this type expresses the rules in one place for tests.
type InvitationRegistry struct {
	mu sync.Mutex

	maxUses int
	// registered is how many distinct emails have been accepted (0 ≤ registered ≤ maxUses).
	registered int
	emails     map[string]struct{}
}

// NewInvitationRegistry returns an empty registry for the given limit, or ErrInvalidMaxUses.
func NewInvitationRegistry(maxUses int) (*InvitationRegistry, error) {
	if err := ValidateMaxUses(maxUses); err != nil {
		return nil, err
	}
	return &InvitationRegistry{
		maxUses: maxUses,
		emails:  make(map[string]struct{}),
	}, nil
}

// Register records interest for email, or returns ErrAlreadyRegistered / ErrLimitReached.
func (r *InvitationRegistry) Register(email Email) error {
	key := email.String()

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.emails[key]; ok {
		return ErrAlreadyRegistered
	}
	if r.registered >= r.maxUses {
		return ErrLimitReached
	}

	r.registered++
	r.emails[key] = struct{}{}
	return nil
}

// RegisteredCount returns how many distinct emails have been accepted (for tests / assertions).
func (r *InvitationRegistry) RegisteredCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.registered
}
