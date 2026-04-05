package provider

import (
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/jwt"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/repository"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/usecase"
)

// Container 
type Container struct {
	UserUsecase         usecase.UserUsecase
	UserTokenRepository repository.UserTokenRepository
	JWTService          jwt.JWTService
}

// New initializes the User module providers
func New(db *mongo.Database, jwtService jwt.JWTService) *Container {

	// repository
	userRepo := repository.NewUserRepository(db)
	userTokenRepo := repository.NewUserTokenRepository(db)

	// usecase
	userUsecase := usecase.NewUsecase(userRepo, userTokenRepo, jwtService)

	return &Container{
		UserUsecase:         userUsecase,
		UserTokenRepository: userTokenRepo,
		JWTService:          jwtService,
	}
}
