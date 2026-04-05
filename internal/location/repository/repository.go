package repository

import (
	"context"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
)

// LocationRepository interface defines DB operations for spatial locations.
type LocationRepository interface {
	Create(ctx context.Context, loc *location.Location) error
	FindByID(ctx context.Context, id string) (*location.Location, error)
	FindAll(ctx context.Context) ([]location.Location, error)
	Update(ctx context.Context, loc *location.Location) error
	Delete(ctx context.Context, id string) error
}
