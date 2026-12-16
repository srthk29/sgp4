package sgp4

import "fmt"

// TleError is returned when parsing or validating a TLE or CSV TLE line fails.
type TleError struct {
	Message string
}

func (e *TleError) Error() string {
	return e.Message
}

// SatelliteError is returned when orbital elements or propagation inputs are invalid.
type SatelliteError struct {
	Message string
}

func (e *SatelliteError) Error() string {
	return e.Message
}

// DecayedError is returned when a propagated satellite's radius falls below Earth's surface (1.0 Earth radii).
// It carries the decay timestamp as well as the computed ECI position and velocity at that time.
type DecayedError struct {
	Decayed  DateTime
	Position Vector
	Velocity Vector
}

func (e *DecayedError) Error() string {
	return fmt.Sprintf("Satellite decayed at %s", e.Decayed.String())
}
