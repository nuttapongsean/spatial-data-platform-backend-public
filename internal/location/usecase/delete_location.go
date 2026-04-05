package usecase

import (
	"context"
)

// DeleteLocation removes a location by its ID.
func (u *locationUsecase) DeleteLocation(ctx context.Context, id string) error {
	return u.locationRepo.Delete(ctx, id)
}
