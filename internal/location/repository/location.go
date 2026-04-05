package repository

import (
	"context"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type locationRepository struct {
	collection *mongo.Collection
}

// NewLocationRepository initializes a MongoDB location repository and creates a GeoJSON index.
func NewLocationRepository(db *mongo.Database) LocationRepository {
	coll := db.Collection("locations")

	// Create spatial index for GeoJSON queries
	indexModel := mongo.IndexModel{
		Keys: bson.M{"geometry": "2dsphere"},
	}
	_, _ = coll.Indexes().CreateOne(context.Background(), indexModel)

	return &locationRepository{
		collection: coll,
	}
}

// Create inserts a new location into MongoDB.
func (r *locationRepository) Create(ctx context.Context, loc *location.Location) error {
	dbModel, err := NewLocationEntity(loc)
	if err != nil {
		return err
	}
	result, err := r.collection.InsertOne(ctx, dbModel)
	if err != nil {
		return err
	}
	loc.ID = result.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

// FindByID finds a location by ID string.
func (r *locationRepository) FindByID(ctx context.Context, id string) (*location.Location, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var dbModel Location
	err = r.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&dbModel)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return dbModel.ToEntity(), nil
}

// FindAll retrieves all locations.
func (r *locationRepository) FindAll(ctx context.Context) ([]location.Location, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var dbModels []Location
	if err := cursor.All(ctx, &dbModels); err != nil {
		return nil, err
	}

	locs := make([]location.Location, len(dbModels))
	for i, m := range dbModels {
		locs[i] = *m.ToEntity()
	}
	return locs, nil
}

// Update updates an existing location.
func (r *locationRepository) Update(ctx context.Context, loc *location.Location) error {
	dbModel, err := NewLocationEntity(loc)
	if err != nil {
		return err
	}
	_, err = r.collection.UpdateByID(ctx, dbModel.ID, bson.M{"$set": dbModel})
	return err
}

// Delete removes a location by ID string.
func (r *locationRepository) Delete(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}
