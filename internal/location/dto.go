package location

// CreateLocationParams represents input data to create a new location.
type CreateLocationParams struct {
	Name     string
	Category string
	Lat      float64
	Lng      float64
}

// UpdateLocationParams represents fields that can be updated for a location.
type UpdateLocationParams struct {
	Name     *string
	Category *string
	Lat      *float64
	Lng      *float64
}

// LocationResult represents the public location data returned by APIs.
type LocationResult struct {
	ID       string
	Name     string
	Category string
	Lat      float64
	Lng      float64
}
