package usecase

import (
	"context"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
)

// ListLocations returns all available locations.
func (u *locationUsecase) ListLocations(ctx context.Context) ([]location.LocationResult, error) {
	entities, err := u.locationRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	results := make([]location.LocationResult, len(entities))
	for i, entity := range entities {
		results[i] = *MapToResult(&entity)
	}

	return results, nil
}
