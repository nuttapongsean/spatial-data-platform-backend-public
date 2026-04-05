// Handler split into individual files. Emptying.
package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
	userapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/user/api"
	"github.com/oapi-codegen/runtime/types"
)

// GetUsers handles GET /users
func (h *userHandler) GetUsers(c echo.Context) error {
	res, err := h.uc.GetUserList(c.Request().Context())
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	users := make([]userapi.User, len(res))
	for i, u := range res {
		users[i] = userapi.User{
			Id:    &u.ID,
			Name:  &u.Name,
			Email: (*types.Email)(&u.Email),
		}
	}

	return response.Success(c, users)
}
