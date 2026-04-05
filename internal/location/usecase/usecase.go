package usecase

import (
	"context"
	"errors"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/repository"
)

// LocationUsecase interface defines business logic for spatial data.
type LocationUsecase interface {
	CreateLocation(ctx context.Context, input location.CreateLocationParams) (*location.LocationResult, error)
	GetLocation(ctx context.Context, id string) (*location.LocationResult, error)
	ListLocations(ctx context.Context) ([]location.LocationResult, error)
	UpdateLocation(ctx context.Context, id string, input location.UpdateLocationParams) (*location.LocationResult, error)
	DeleteLocation(ctx context.Context, id string) error
}

type locationUsecase struct {
	locationRepo repository.LocationRepository
}

// NewUsecase creates a new instance of LocationUsecase.
func NewUsecase(repo repository.LocationRepository) LocationUsecase {
	return &locationUsecase{
		locationRepo: repo,
	}
}

func validateCoordinates(coords []float64) error {
	if len(coords) != 2 {
		return errors.New("coordinates must have 2 elements [lng, lat]")
	}
	lng, lat := coords[0], coords[1]
	if lng < -180 || lng > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	if lat < -90 || lat > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	return nil
}

// MapToResult converts Location entity to LocationResult DTO.
func MapToResult(loc *location.Location) *location.LocationResult {
	if loc == nil {
		return nil
	}
	return &location.LocationResult{
		ID:       loc.ID,
		Name:     loc.Properties.Name,
		Category: loc.Properties.Categories,
		Lng:      loc.Geometry.Coordinates[0],
		Lat:      loc.Geometry.Coordinates[1],
	}
}
