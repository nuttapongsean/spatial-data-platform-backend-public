package usecase

import (
	"context"
	"errors"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
)

// GetUserList retrieves all users.
func (u *userUsecase) GetUserList(ctx context.Context) ([]user.UserResult, error) {
	users, err := u.userRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return nil, errors.New("user not found")
	}

	result := make([]user.UserResult, len(users))
	for i, uE := range users {
		result[i] = user.UserResult{
			ID:    uE.ID,
			Name:  uE.Name,
			Email: uE.Email,
		}
	}

	return result, nil
}
