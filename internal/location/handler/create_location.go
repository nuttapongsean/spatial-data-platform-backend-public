package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	locationapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/request"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// CreateLocation handles requests to create a new location.
func (h *LocationHandler) CreateLocation(c echo.Context) error {
	var req locationapi.CreateLocationJSONRequestBody
	if err := request.BindAndValidate(c, &req); err != nil {
		return err
	}

	params := location.CreateLocationParams{
		Name:     req.Name,
		Category: req.Category,
		Lat:      float64(req.Lat),
		Lng:      float64(req.Lng),
	}

	result, err := h.uc.CreateLocation(c.Request().Context(), params)
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	return response.Success(c, mapLocationToAPI(result))
}
