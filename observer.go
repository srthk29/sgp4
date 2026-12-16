package sgp4

import (
	"math"
	"sync"
)

// Observer represents a ground station location used to compute topocentric look angles.
// Methods on Observer are safe for concurrent use.
type Observer struct {
	mu  sync.Mutex
	geo CoordGeodetic
	eci Eci
}

// NewObserver constructs an Observer from latitude/longitude in degrees and altitude in kilometers.
func NewObserver(latDeg, lonDeg, altKm float64) *Observer {
	return NewObserverFromGeodetic(NewCoordGeodetic(latDeg, lonDeg, altKm))
}

// NewObserverFromGeodetic constructs an Observer from a CoordGeodetic.
func NewObserverFromGeodetic(geo CoordGeodetic) *Observer {
	return &Observer{
		geo: geo,
		eci: NewEciFromGeodetic(DateTime{}, geo),
	}
}

// SetLocation updates the observer's geodetic location.
func (o *Observer) SetLocation(geo CoordGeodetic) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.geo = geo
	o.eci.Update(o.eci.DateTime(), o.geo)
}

// Location returns the observer's current geodetic location.
func (o *Observer) Location() CoordGeodetic {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.geo
}

// GetLookAngle computes the topocentric azimuth, elevation, range, and range rate from the observer to eci.
func (o *Observer) GetLookAngle(eci Eci) (CoordTopocentric, error) {
	o.mu.Lock()
	dt := eci.DateTime()
	if !o.eci.DateTime().Equals(dt) {
		o.eci.Update(dt, o.geo)
	}
	obsPos := o.eci.Position()
	obsVel := o.eci.Velocity()
	geo := o.geo
	o.mu.Unlock()

	rangeRate := eci.Velocity().Sub(obsVel)
	rng := eci.Position().Sub(obsPos)

	if !isFinite(rng.X) || !isFinite(rng.Y) || !isFinite(rng.Z) {
		return CoordTopocentric{}, &SatelliteError{Message: "Error: (range not finite)"}
	}

	rng.W = rng.Magnitude()
	if !(rng.W > 0.0) {
		return CoordTopocentric{}, &SatelliteError{Message: "Error: (range zero or not finite)"}
	}

	theta := dt.ToLocalMeanSiderealTime(geo.Longitude)

	sinLat := math.Sin(geo.Latitude)
	cosLat := math.Cos(geo.Latitude)
	sinTheta := math.Sin(theta)
	cosTheta := math.Cos(theta)

	topS := sinLat*cosTheta*rng.X + sinLat*sinTheta*rng.Y - cosLat*rng.Z
	topE := -sinTheta*rng.X + cosTheta*rng.Y
	topZ := cosLat*cosTheta*rng.X + cosLat*sinTheta*rng.Y + sinLat*rng.Z
	az := math.Atan(-topE / topS)

	if topS > 0.0 {
		az += PI
	}
	if az < 0.0 {
		az += 2.0 * PI
	}

	el := math.Asin(Clamp(topZ/rng.W, -1.0, 1.0))
	rate := rng.Dot(rangeRate) / rng.W

	return CoordTopocentric{
		Azimuth:   az,
		Elevation: el,
		Range:     rng.W,
		RangeRate: rate,
	}, nil
}
