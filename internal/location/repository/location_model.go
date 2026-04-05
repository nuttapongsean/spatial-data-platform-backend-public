package repository

import (
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Geometry represents spatial data for MongoDB.
type Geometry struct {
	Type        string    `bson:"type"`
	Coordinates []float64 `bson:"coordinates"`
}

// Properties represents extra attributes in MongoDB.
type Properties struct {
	Name        string `bson:"name"`
	Description string `bson:"description"`
	Categories  string `bson:"categories"`
}

// Location represents the database model for location.
type Location struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	Type       string             `bson:"type"`
	Geometry   Geometry           `bson:"geometry"`
	Properties Properties         `bson:"properties"`
	CreatedAt  time.Time          `bson:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at"`
}

// ToEntity converts database model to domain entity.
func (m *Location) ToEntity() *location.Location {
	return &location.Location{
		ID:   m.ID.Hex(),
		Type: m.Type,
		Geometry: location.Geometry{
			Type:        m.Geometry.Type,
			Coordinates: m.Geometry.Coordinates,
		},
		Properties: location.LocationProperties{
			Name:        m.Properties.Name,
			Description: m.Properties.Description,
			Categories:  m.Properties.Categories,
		},
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// NewLocationEntity converts domain entity to database model.
func NewLocationEntity(loc *location.Location) (*Location, error) {
	var id primitive.ObjectID
	var err error
	if loc.ID != "" {
		id, err = primitive.ObjectIDFromHex(loc.ID)
		if err != nil {
			return nil, err
		}
	}

	return &Location{
		ID:   id,
		Type: loc.Type,
		Geometry: Geometry{
			Type:        loc.Geometry.Type,
			Coordinates: loc.Geometry.Coordinates,
		},
		Properties: Properties{
			Name:        loc.Properties.Name,
			Description: loc.Properties.Description,
			Categories:  loc.Properties.Categories,
		},
		CreatedAt: loc.CreatedAt,
		UpdatedAt: loc.UpdatedAt,
	}, nil
}
