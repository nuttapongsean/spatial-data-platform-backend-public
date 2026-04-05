package handler

import (
	"github.com/labstack/echo/v4"
	locationapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/request"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/shared/response"
)

// UpdateLocation handles requests to modify an existing location.
func (h *LocationHandler) UpdateLocation(c echo.Context, id string) error {
	var req locationapi.UpdateLocationJSONRequestBody
	if err := request.BindAndValidate(c, &req); err != nil {
		return err
	}

	params := location.UpdateLocationParams{
		Name:     req.Name,
		Category: req.Category,
	}

	if req.Lat != nil {
		lat := float64(*req.Lat)
		params.Lat = &lat
	}
	if req.Lng != nil {
		lng := float64(*req.Lng)
		params.Lng = &lng
	}

	result, err := h.uc.UpdateLocation(c.Request().Context(), id, params)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, mapLocationToAPI(result))
}
