package sgp4

import "fmt"

// CoordGeodetic stores a geodetic location with latitude and longitude in radians
// and altitude in kilometers.
type CoordGeodetic struct {
	Latitude  float64
	Longitude float64
	Altitude  float64
}

// NewCoordGeodetic constructs a CoordGeodetic from latitude/longitude in degrees and altitude in km.
func NewCoordGeodetic(latDeg, lonDeg, altKm float64) CoordGeodetic {
	return CoordGeodetic{
		Latitude:  DegreesToRadians(latDeg),
		Longitude: DegreesToRadians(lonDeg),
		Altitude:  altKm,
	}
}

// NewCoordGeodeticRad constructs a CoordGeodetic from latitude/longitude in radians and altitude in km.
func NewCoordGeodeticRad(latRad, lonRad, altKm float64) CoordGeodetic {
	return CoordGeodetic{
		Latitude:  latRad,
		Longitude: lonRad,
		Altitude:  altKm,
	}
}

// String formats the geodetic coordinate in degrees and kilometers.
func (g CoordGeodetic) String() string {
	return fmt.Sprintf("Lat: %8.3f, Lon: %8.3f, Alt: %10.3f",
		RadiansToDegrees(g.Latitude), RadiansToDegrees(g.Longitude), g.Altitude)
}

// CoordTopocentric stores a topocentric look angle: azimuth and elevation in radians,
// range in kilometers, and range rate in kilometers/second.
type CoordTopocentric struct {
	Azimuth   float64
	Elevation float64
	Range     float64
	RangeRate float64
}

// String formats the topocentric coordinate with azimuth/elevation in degrees and range/rate in km and km/s.
func (t CoordTopocentric) String() string {
	return fmt.Sprintf("Az: %8.3f, El: %8.3f, Rng: %10.3f, Rng Rt: %7.3f",
		RadiansToDegrees(t.Azimuth), RadiansToDegrees(t.Elevation), t.Range, t.RangeRate)
}
