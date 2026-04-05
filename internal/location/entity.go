package location

import (
	"time"
)

// Geometry represents GeoJSON geometry.
type Geometry struct {
	Type        string
	Coordinates []float64
}

// LocationProperties represents additional attributes for a location.
type LocationProperties struct {
	Name        string
	Description string
	Categories  string
}

// Location represents the core business entity of a spatial point.
type Location struct {
	ID         string
	Type       string
	Geometry   Geometry
	Properties LocationProperties
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
