package repository

import (
	"context"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type userTokenRepository struct {
	collection *mongo.Collection
}

// NewUserTokenRepository initializes and returns a MongoDB user token repository.
func NewUserTokenRepository(db *mongo.Database) UserTokenRepository {
	return &userTokenRepository{
		collection: db.Collection("user_tokens"),
	}
}

// Create inserts a new token
func (r *userTokenRepository) Create(token *user.UserToken) error {
	dbModel, err := NewUserTokenEntity(token)
	if err != nil {
		return err
	}
	result, err := r.collection.InsertOne(context.Background(), dbModel)
	if err != nil {
		return err
	}
	token.ID = result.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

// FindActiveByToken finds an active token
func (r *userTokenRepository) FindActiveByToken(tokenStr string) (*user.UserToken, error) {
	ctx := context.Background()
	filter := bson.M{
		"token":   tokenStr,
		"revoked": false,
		"expires_at": bson.M{
			"$gt": time.Now(),
		},
	}

	var dbModel UserToken
	err := r.collection.FindOne(ctx, filter).Decode(&dbModel)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return dbModel.ToEntity(), nil
}

// RevokeToken revokes a single token
func (r *userTokenRepository) RevokeToken(tokenStr string) error {
	ctx := context.Background()
	filter := bson.M{"token": tokenStr}
	update := bson.M{"$set": bson.M{"revoked": true}}

	_, err := r.collection.UpdateOne(ctx, filter, update, options.Update().SetUpsert(false))
	return err
}

// RevokeByUserID revokes all tokens for user
func (r *userTokenRepository) RevokeByUserID(ctx context.Context, userID string) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}
	filter := bson.M{
		"user_id": objID,
		"revoked": false,
	}
	update := bson.M{"$set": bson.M{"revoked": true}}

	_, err = r.collection.UpdateMany(ctx, filter, update)
	return err
}
