package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"inviter/internal/domain"
	"inviter/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	invitationsColl   = "invitations"
	registrationsColl = "invitation_registrations"
)

type Mongo struct {
	client *mongo.Client
	db     *mongo.Database
}

// Connect dials MongoDB and pings once; dbName selects the database for all collections below.
func Connect(ctx context.Context, uri, dbName string) (*Mongo, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return &Mongo{client: client, db: client.Database(dbName)}, nil
}

func (m *Mongo) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// Ping checks connectivity to MongoDB (readiness).
func (m *Mongo) Ping(ctx context.Context) error {
	return m.client.Ping(ctx, nil)
}

// EnsureIndexes creates unique indexes: invitation code, and (invitationCode, email) for registrations.
func (m *Mongo) EnsureIndexes(ctx context.Context) error {
	_, err := m.db.Collection(invitationsColl).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = m.db.Collection(registrationsColl).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "invitationCode", Value: 1},
			{Key: "email", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	return err
}

// SeedInvitations upserts the three default invitations without overwriting existing rows (setOnInsert).
func (m *Mongo) SeedInvitations(ctx context.Context) error {
	seed := []model.Invitation{
		{Code: "twitter-reg1", MaxUses: 100, UsedCount: 0},
		{Code: "telegram-test", MaxUses: 50, UsedCount: 0},
		{Code: "instagram-hello", MaxUses: 10, UsedCount: 0},
	}
	for _, inv := range seed {
		if err := domain.ValidateMaxUses(inv.MaxUses); err != nil {
			return fmt.Errorf("seed %q: %w", inv.Code, err)
		}
		filter := bson.M{"code": inv.Code}
		update := bson.M{"$setOnInsert": bson.M{
			"code":      inv.Code,
			"maxUses":   inv.MaxUses,
			"usedCount": inv.UsedCount,
		}}
		opts := options.Update().SetUpsert(true)
		_, err := m.db.Collection(invitationsColl).UpdateOne(ctx, filter, update, opts)
		if err != nil {
			return err
		}
	}
	return nil
}

// ReplaceInvitation sets or replaces a single invitation document (tests, e2e setup).
func (m *Mongo) ReplaceInvitation(ctx context.Context, code string, maxUses, usedCount int) error {
	if err := domain.ValidateMaxUses(maxUses); err != nil {
		return err
	}
	if usedCount < 0 {
		return fmt.Errorf("usedCount must be non-negative")
	}
	doc := model.Invitation{Code: code, MaxUses: maxUses, UsedCount: usedCount}
	_, err := m.db.Collection(invitationsColl).ReplaceOne(ctx, bson.M{"code": code}, doc, options.Replace().SetUpsert(true))
	return err
}

// ReserveSlot atomically increments usedCount when usedCount < maxUses (single findOneAndUpdate).
// If no document matched, it distinguishes missing invitation (404 domain error) from full quota (limit error).
func (m *Mongo) ReserveSlot(ctx context.Context, code string) error {
	filter := bson.M{
		"code": code,
		"$expr": bson.M{
			"$lt": bson.A{"$usedCount", "$maxUses"},
		},
	}
	update := bson.M{"$inc": bson.M{"usedCount": 1}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var out model.Invitation
	err := m.db.Collection(invitationsColl).FindOneAndUpdate(ctx, filter, update, opts).Decode(&out)
	if err == nil {
		return nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}

	var inv model.Invitation
	err = m.db.Collection(invitationsColl).FindOne(ctx, bson.M{"code": code}).Decode(&inv)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.ErrInvitationNotFound
	}
	if err != nil {
		return err
	}
	return domain.ErrLimitReached
}

func (m *Mongo) RollbackReservation(ctx context.Context, code string) error {
	_, err := m.db.Collection(invitationsColl).UpdateOne(ctx,
		bson.M{"code": code},
		bson.M{"$inc": bson.M{"usedCount": -1}},
	)
	return err
}

// HasRegistration reports whether a registration row exists (duplicate check before reserving a slot).
func (m *Mongo) HasRegistration(ctx context.Context, code, email string) (bool, error) {
	var out model.Registration
	err := m.db.Collection(registrationsColl).FindOne(ctx, bson.M{
		"invitationCode": code,
		"email":          email,
	}).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// InsertRegistration inserts a registration; duplicate key on (invitationCode, email) → ErrAlreadyRegistered.
func (m *Mongo) InsertRegistration(ctx context.Context, code, email string) error {
	doc := model.Registration{
		InvitationCode: code,
		Email:          email,
		CreatedAt:      time.Now().UTC(),
	}
	_, err := m.db.Collection(registrationsColl).InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrAlreadyRegistered
	}
	return err
}
