package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/user"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/request"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/oapi-codegen/runtime/types"
)

// Register handles HTTP request for user registration.
func (h *userHandler) Register(ctx echo.Context) error {
	var req userapi.RegisterRequest
	if err := request.BindAndValidate(ctx, &req); err != nil {
		return err
	}

	params := user.RegisterParams{
		Name:     req.Name,
		Email:    string(req.Email),
		Password: req.Password,
	}

	result, err := h.uc.Register(ctx.Request().Context(), params)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"message": err.Error(), "status": false})
	}

	return ctx.JSON(http.StatusCreated, userapi.UserResponse{
		Status:  &([]bool{true}[0]),
		Message: &([]string{"User registered successfully"}[0]),
		Data: &userapi.User{
			Id:    &result.ID,
			Name:  &result.Name,
			Email: (*types.Email)(&result.Email),
		},
	})
}
