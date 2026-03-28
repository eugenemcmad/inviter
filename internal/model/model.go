package model

import "time"

// Invitation is the BSON document for an invitation. UsedCount is how many registrations
// have been committed; ReserveSlot increments it when under MaxUses.
type Invitation struct {
	Code      string `bson:"code"`
	MaxUses   int    `bson:"maxUses"`
	UsedCount int    `bson:"usedCount"`
}

type Registration struct {
	InvitationCode string    `bson:"invitationCode"`
	Email          string    `bson:"email"`
	CreatedAt      time.Time `bson:"createdAt"`
}
