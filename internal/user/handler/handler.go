package handler

import (
	"github.com/labstack/echo/v4"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/usecase"
)

type userHandler struct {
	uc usecase.UserUsecase
}

func NewHandler(uc usecase.UserUsecase) userapi.ServerInterface {
	return &userHandler{
		uc: uc,
	}
}

// RegisterUserRoutes registers all user-related routes with the Echo group
func RegisterUserRoutes(g *echo.Group, userHandler userapi.ServerInterface) {
	userapi.RegisterHandlers(g, userHandler)
}
