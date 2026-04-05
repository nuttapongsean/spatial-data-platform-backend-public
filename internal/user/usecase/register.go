package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

// Register handles public user registration.
func (u *userUsecase) Register(ctx context.Context, input user.RegisterParams) (*user.UserResult, error) {
	if input.Name == "" || input.Email == "" || input.Password == "" {
		return nil, errors.New("name, email and password are required")
	}

	existingUser, _ := u.userRepo.FindByEmail(ctx, input.Email)
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	userEntity := &user.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(hashedPassword),
		Role:         "user", // Default role
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := u.userRepo.Create(ctx, userEntity); err != nil {
		return nil, err
	}

	return &user.UserResult{
		ID:    userEntity.ID,
		Name:  userEntity.Name,
		Email: userEntity.Email,
	}, nil
}
