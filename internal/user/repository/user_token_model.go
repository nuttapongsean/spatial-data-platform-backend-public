package repository

import (
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	Token     string             `bson:"token"`
	ExpiresAt time.Time          `bson:"expires_at"`
	CreatedAt time.Time          `bson:"created_at"`
	Revoked   bool               `bson:"revoked"`
}

func (m *UserToken) ToEntity() *user.UserToken {
	return &user.UserToken{
		ID:        m.ID.Hex(),
		UserID:    m.UserID.Hex(),
		Token:     m.Token,
		ExpiresAt: m.ExpiresAt,
		CreatedAt: m.CreatedAt,
		Revoked:   m.Revoked,
	}
}

func NewUserTokenEntity(t *user.UserToken) (*UserToken, error) {
	var id primitive.ObjectID
	var userID primitive.ObjectID
	var err error
	if t.ID != "" {
		id, err = primitive.ObjectIDFromHex(t.ID)
		if err != nil {
			return nil, err
		}
	}
	if t.UserID != "" {
		userID, err = primitive.ObjectIDFromHex(t.UserID)
		if err != nil {
			return nil, err
		}
	}
	return &UserToken{
		ID:        id,
		UserID:    userID,
		Token:     t.Token,
		ExpiresAt: t.ExpiresAt,
		CreatedAt: t.CreatedAt,
		Revoked:   t.Revoked,
	}, nil
}
