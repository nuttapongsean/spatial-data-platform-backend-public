package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
)

// UpdateLocation modifies an existing location's properties or geometry.
func (u *locationUsecase) UpdateLocation(ctx context.Context, id string, input location.UpdateLocationParams) (*location.LocationResult, error) {
	existing, err := u.locationRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("location not found")
	}

	if input.Name != nil {
		existing.Properties.Name = *input.Name
	}
	if input.Category != nil {
		existing.Properties.Categories = *input.Category
	}

	if input.Lat != nil && input.Lng != nil {
		existing.Geometry.Coordinates = []float64{*input.Lng, *input.Lat}
	} else if input.Lat != nil {
		existing.Geometry.Coordinates[1] = *input.Lat
	} else if input.Lng != nil {
		existing.Geometry.Coordinates[0] = *input.Lng
	}

	existing.UpdatedAt = time.Now()

	if err := u.locationRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return MapToResult(existing), nil
}
