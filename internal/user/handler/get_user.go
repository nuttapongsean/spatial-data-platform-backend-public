package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/oapi-codegen/runtime/types"
)

// GetUsersId handles GET /users/:id
func (h *userHandler) GetUsersId(c echo.Context, id string) error {
	res, err := h.uc.GetUser(c.Request().Context(), id)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, userapi.User{
		Id:    &res.ID,
		Name:  &res.Name,
		Email: (*types.Email)(&res.Email),
	})
}
