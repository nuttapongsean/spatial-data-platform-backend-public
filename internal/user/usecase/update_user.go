package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
)

// UpdateUser updates user information.
// UpdateUser handles business logic for updating user information.
func (u *userUsecase) UpdateUser(ctx context.Context, id string, input user.UpdateUserParams) (*user.UserResult, error) {
	userEntity, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if userEntity == nil {
		return nil, errors.New("user not found")
	}

	// Update name
	if input.Name != nil {
		userEntity.Name = *input.Name
	}

	userEntity.UpdatedAt = time.Now()

	if err := u.userRepo.Update(ctx, userEntity); err != nil {
		return nil, err
	}

	return &user.UserResult{
		ID:    userEntity.ID,
		Name:  userEntity.Name,
		Email: userEntity.Email,
	}, nil
}
