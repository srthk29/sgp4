package sgp4

import "math"

// OrbitalElements holds the extracted and recovered orbital elements used by the SGP4 propagator.
type OrbitalElements struct {
	meanAnomaly            float64
	ascendingNode          float64
	argumentPerigee        float64
	eccentricity           float64
	inclination            float64
	meanMotion             float64
	bstar                  float64
	recoveredSemiMajorAxis float64
	recoveredMeanMotion    float64
	perigee                float64
	period                 float64
	epoch                  DateTime
}

// NewOrbitalElements extracts and validates orbital elements from a Tle and recovers
// the Brouwer mean motion (xnodp) and semi-major axis (aodp).
func NewOrbitalElements(tle *Tle) (OrbitalElements, error) {
	if tle == nil {
		return OrbitalElements{}, &SatelliteError{Message: "Error: (nil TLE)"}
	}

	oe := OrbitalElements{
		meanAnomaly:     tle.MeanAnomaly(false),
		ascendingNode:   tle.RightAscendingNode(false),
		argumentPerigee: tle.ArgumentPerigee(false),
		eccentricity:    tle.Eccentricity(),
		inclination:     tle.Inclination(false),
		meanMotion:      tle.MeanMotion() * TwoPI / MinutesPerDay,
		bstar:           tle.BStar(),
		epoch:           tle.Epoch(),
	}

	if !isFinite(oe.meanMotion) || !(oe.meanMotion > 0.0) {
		return OrbitalElements{}, &SatelliteError{Message: "Error: (mean motion <= 0.0 or not finite)"}
	}
	if !isFinite(oe.eccentricity) || oe.eccentricity < 0.0 || oe.eccentricity > 0.999 {
		return OrbitalElements{}, &SatelliteError{Message: "Error: (eccentricity out of range or not finite)"}
	}
	if !isFinite(oe.inclination) || oe.inclination < 0.0 || oe.inclination > PI {
		return OrbitalElements{}, &SatelliteError{Message: "Error: (inclination out of range or not finite)"}
	}

	a1 := math.Pow(XKE/oe.meanMotion, TwoThird)
	cosio := math.Cos(oe.inclination)
	theta2 := cosio * cosio
	x3thm1 := 3.0*theta2 - 1.0
	eosq := oe.eccentricity * oe.eccentricity
	betao2 := 1.0 - eosq
	betao := math.Sqrt(betao2)
	temp := (1.5 * CK2) * x3thm1 / (betao * betao2)
	del1 := temp / (a1 * a1)
	a0 := a1 * (1.0 - del1*(1.0/3.0+del1*(1.0+del1*134.0/81.0)))
	del0 := temp / (a0 * a0)

	oe.recoveredMeanMotion = oe.meanMotion / (1.0 + del0)
	oe.recoveredSemiMajorAxis = a0 / (1.0 - del0)

	if !isFinite(a1) || !isFinite(del1) || !isFinite(a0) || !isFinite(del0) ||
		!isFinite(oe.recoveredMeanMotion) || !isFinite(oe.recoveredSemiMajorAxis) {
		return OrbitalElements{}, &SatelliteError{Message: "Error: (recovered orbital elements not finite)"}
	}

	oe.perigee = (oe.recoveredSemiMajorAxis*(1.0-oe.eccentricity) - AE) * XKMPER
	oe.period = TwoPI / oe.recoveredMeanMotion

	return oe, nil
}

// MeanAnomaly returns XMO in radians.
func (o OrbitalElements) MeanAnomaly() float64 { return o.meanAnomaly }

// AscendingNode returns XNODEO in radians.
func (o OrbitalElements) AscendingNode() float64 { return o.ascendingNode }

// ArgumentPerigee returns OMEGAO in radians.
func (o OrbitalElements) ArgumentPerigee() float64 { return o.argumentPerigee }

// Eccentricity returns EO.
func (o OrbitalElements) Eccentricity() float64 { return o.eccentricity }

// Inclination returns XINCL in radians.
func (o OrbitalElements) Inclination() float64 { return o.inclination }

// MeanMotion returns XNO in radians/minute.
func (o OrbitalElements) MeanMotion() float64 { return o.meanMotion }

// BStar returns BSTAR.
func (o OrbitalElements) BStar() float64 { return o.bstar }

// RecoveredSemiMajorAxis returns AODP in Earth radii.
func (o OrbitalElements) RecoveredSemiMajorAxis() float64 { return o.recoveredSemiMajorAxis }

// RecoveredMeanMotion returns XNODP in radians/minute.
func (o OrbitalElements) RecoveredMeanMotion() float64 { return o.recoveredMeanMotion }

// Perigee returns perigee altitude in kilometers.
func (o OrbitalElements) Perigee() float64 { return o.perigee }

// Period returns orbital period in minutes.
func (o OrbitalElements) Period() float64 { return o.period }

// Epoch returns the element set epoch.
func (o OrbitalElements) Epoch() DateTime { return o.epoch }
