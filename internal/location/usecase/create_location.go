package usecase

import (
	"context"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
)

// CreateLocation handles logic for creating a new spatial location.
func (u *locationUsecase) CreateLocation(ctx context.Context, input location.CreateLocationParams) (*location.LocationResult, error) {
	entity := &location.Location{
		Type: "Feature",
		Geometry: location.Geometry{
			Type:        "Point",
			Coordinates: []float64{input.Lng, input.Lat},
		},
		Properties: location.LocationProperties{
			Name:       input.Name,
			Categories: input.Category,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.locationRepo.Create(ctx, entity); err != nil {
		return nil, err
	}

	return MapToResult(entity), nil
}
