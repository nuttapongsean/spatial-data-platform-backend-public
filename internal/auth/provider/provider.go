package provider

import (
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/handler"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/usecase"
	authapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/auth/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
)

type Container struct {
	AuthUsecase     usecase.AuthUsecase
	AuthHandler     authapi.ServerInterface
}

func New(userRepo repository.UserRepository, userTokenRepo repository.UserTokenRepository, jwtService jwt.JWTService) *Container {
	authUsecase := usecase.NewAuthUsecase(userRepo, userTokenRepo, jwtService)
	authHandler := handler.NewHandler(authUsecase)

	return &Container{
		AuthUsecase:     authUsecase,
		AuthHandler:     authHandler,
	}
}
