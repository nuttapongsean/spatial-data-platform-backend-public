package usecase

import (
	"context"
	"errors"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
)

// GetUser retrieves a basic user by ID.
func (u *userUsecase) GetUser(ctx context.Context, id string) (*user.UserResult, error) {
	userEntity, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if userEntity == nil {
		return nil, errors.New("user not found")
	}

	return &user.UserResult{
		ID:    userEntity.ID,
		Name:  userEntity.Name,
		Email: userEntity.Email,
	}, nil
}