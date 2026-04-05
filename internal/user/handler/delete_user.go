package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// DeleteUser handles DELETE /users/:id
func (h *userHandler) DeleteUser(c echo.Context, id string) error {
	if err := h.uc.DeleteUser(c.Request().Context(), id); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, nil)
}
