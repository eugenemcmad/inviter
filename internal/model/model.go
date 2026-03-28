package model

import "time"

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
