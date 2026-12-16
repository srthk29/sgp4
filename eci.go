package sgp4

import "math"

// Eci stores an Earth-Centered Inertial (TEME) position and velocity at a given DateTime.
type Eci struct {
	dt       DateTime
	position Vector
	velocity Vector
}

// NewEciFromLatLonAlt converts geodetic coordinates (latitude/longitude in degrees, altitude in km)
// at dt into ECI coordinates.
func NewEciFromLatLonAlt(dt DateTime, latDeg, lonDeg, altKm float64) Eci {
	return NewEciFromGeodetic(dt, NewCoordGeodetic(latDeg, lonDeg, altKm))
}

// NewEciFromGeodetic converts a CoordGeodetic at dt into ECI coordinates.
func NewEciFromGeodetic(dt DateTime, geo CoordGeodetic) Eci {
	var e Eci
	e.Update(dt, geo)
	return e
}

// NewEciPosition constructs an Eci from a DateTime and position vector (zero velocity).
func NewEciPosition(dt DateTime, position Vector) Eci {
	return Eci{dt: dt, position: position}
}

// NewEci constructs an Eci from a DateTime, position vector, and velocity vector.
func NewEci(dt DateTime, position, velocity Vector) Eci {
	return Eci{dt: dt, position: position, velocity: velocity}
}

// Update recomputes this Eci from a new DateTime and geodetic position.
func (e *Eci) Update(dt DateTime, geo CoordGeodetic) {
	e.dt = dt

	mfactor := TwoPI * (OmegaE / SecondsPerDay)
	theta := e.dt.ToLocalMeanSiderealTime(geo.Longitude)

	sinLat := math.Sin(geo.Latitude)
	c := 1.0 / math.Sqrt(1.0+F*(F-2.0)*sinLat*sinLat)
	s := (1.0 - F) * (1.0 - F) * c
	achcp := (XKMPER*c + geo.Altitude) * math.Cos(geo.Latitude)

	e.position.X = achcp * math.Cos(theta)
	e.position.Y = achcp * math.Sin(theta)
	e.position.Z = (XKMPER*s + geo.Altitude) * sinLat
	e.position.W = e.position.Magnitude()

	e.velocity.X = -mfactor * e.position.Y
	e.velocity.Y = mfactor * e.position.X
	e.velocity.Z = 0.0
	e.velocity.W = e.velocity.Magnitude()
}

// Position returns the ECI position vector in kilometers.
func (e Eci) Position() Vector { return e.position }

// Velocity returns the ECI velocity vector in kilometers/second.
func (e Eci) Velocity() Vector { return e.velocity }

// DateTime returns the timestamp associated with this ECI state.
func (e Eci) DateTime() DateTime { return e.dt }

// ToGeodetic converts the ECI position to geodetic coordinates (radians and km).
func (e Eci) ToGeodetic() CoordGeodetic {
	theta := AcTan(e.position.Y, e.position.X)
	lon := WrapNegPosPI(theta - e.dt.ToGreenwichSiderealTime())
	r := math.Sqrt(e.position.X*e.position.X + e.position.Y*e.position.Y)
	e2 := F * (2.0 - F)

	lat := AcTan(e.position.Z, r)
	var c float64
	for range 10 {
		phi := lat
		sinphi := math.Sin(phi)
		c = 1.0 / math.Sqrt(1.0-e2*sinphi*sinphi)
		lat = AcTan(e.position.Z+XKMPER*c*e2*sinphi, r)
		if math.Abs(lat-phi) < 1e-10 {
			break
		}
	}

	alt := r/math.Cos(lat) - XKMPER*c
	return NewCoordGeodeticRad(lat, lon, alt)
}
