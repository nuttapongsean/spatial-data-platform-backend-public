package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location"
	locationapi "github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/api"
	"github.com/nuttapongsaen/spatial-data-platform-backend/internal/location/usecase"
)

// LocationHandler implements the generated ServerInterface for location module.
type LocationHandler struct {
	uc usecase.LocationUsecase
}

// NewHandler creates a new instance of LocationHandler.
func NewHandler(uc usecase.LocationUsecase) locationapi.ServerInterface {
	return &LocationHandler{uc: uc}
}

// RegisterLocationRoutes registers the location handlers to the Echo group.
func RegisterLocationRoutes(g *echo.Group, handler locationapi.ServerInterface) {
	locationapi.RegisterHandlers(g, handler)
}

func mapLocationToAPI(l *location.LocationResult) locationapi.Location {
	if l == nil {
		return locationapi.Location{}
	}

	return locationapi.Location{
		Id:       l.ID,
		Name:     l.Name,
		Category: l.Category,
		Lat:      l.Lat,
		Lng:      l.Lng,
	}
}
