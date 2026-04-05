package usecase

import (
	"context"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
)

// GetLocation retrieves a specific location by its ID.
func (u *locationUsecase) GetLocation(ctx context.Context, id string) (*location.LocationResult, error) {
	entity, err := u.locationRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return MapToResult(entity), nil
}
