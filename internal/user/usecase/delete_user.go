package usecase

import (
	"context"
)

// DeleteUser removes a user by ID and revokes all active tokens.
func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	// Revoke all active tokens for this user before deletion
	_ = u.userTokenRepo.RevokeByUserID(ctx, id)

	return u.userRepo.Delete(ctx, id)
}
