package repository

import (
	"context"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type userRepository struct {
	collection *mongo.Collection
}

// NewUserRepository initializes and returns a MongoDB user repository.
func NewUserRepository(db *mongo.Database) UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

// Create inserts a new user
func (r *userRepository) Create(ctx context.Context, u *user.User) error {
	dbModel, err := NewUserEntity(u)
	if err != nil {
		return err
	}
	result, err := r.collection.InsertOne(ctx, dbModel)
	if err != nil {
		return err
	}

	u.ID = result.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

// FindByID finds a user by string ID
func (r *userRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var dbModel User
	err = r.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&dbModel)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return dbModel.ToEntity(), nil
}

// FindByEmail finds a user by email
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var dbModel User

	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&dbModel)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return dbModel.ToEntity(), nil
}

// FindAll retrieves all users
func (r *userRepository) FindAll(ctx context.Context) ([]user.User, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var dbModels []User
	if err := cursor.All(ctx, &dbModels); err != nil {
		return nil, err
	}

	users := make([]user.User, len(dbModels))
	for i, m := range dbModels {
		users[i] = *m.ToEntity()
	}

	return users, nil
}

// Update updates an existing user
func (r *userRepository) Update(ctx context.Context, u *user.User) error {
	dbModel, err := NewUserEntity(u)
	if err != nil {
		return err
	}
	_, err = r.collection.UpdateByID(
		ctx,
		dbModel.ID,
		bson.M{"$set": dbModel},
	)
	return err
}

// Delete removes a user by ID string
func (r *userRepository) Delete(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}
