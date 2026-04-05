package usecase

import (
	"context"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
)

// UserUsecase interface defines business logic for users
type UserUsecase interface {
	CreateUser(ctx context.Context, input user.CreateUserParams) (*user.UserResult, error)
	Register(ctx context.Context, input user.RegisterParams) (*user.UserResult, error)
	GetUser(ctx context.Context, id string) (*user.UserResult, error)
	GetUserList(ctx context.Context) ([]user.UserResult, error)
	UpdateUser(ctx context.Context, id string, input user.UpdateUserParams) (*user.UserResult, error)
	DeleteUser(ctx context.Context, id string) error
}

type userUsecase struct {
	userRepo      repository.UserRepository
	userTokenRepo repository.UserTokenRepository
	jwtService    jwt.JWTService
}

// NewUsecase creates a new user usecase instance.
func NewUsecase(userRepo repository.UserRepository, userTokenRepo repository.UserTokenRepository, jwtService jwt.JWTService) UserUsecase {
	return &userUsecase{
		userRepo:      userRepo,
		userTokenRepo: userTokenRepo,
		jwtService:    jwtService,
	}
}
