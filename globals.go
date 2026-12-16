package sgp4

import "math"

// SGP4/WGS-72 physical and mathematical constants matching libsgp4/Globals.h.
const (
	AE     = 1.0
	Q0     = 120.0
	S0     = 78.0
	MU     = 398600.8
	XKMPER = 6378.135
	XJ2    = 1.082616e-3
	XJ3    = -2.53881e-6
	XJ4    = -1.65597e-6

	CK2 = 0.5 * XJ2 * AE * AE
	CK4 = -0.375 * XJ4 * AE * AE * AE * AE

	S = AE * (1.0 + S0/XKMPER)

	PI       = 3.14159265358979323846264338327950288419716939937510582
	TwoPI    = 2.0 * PI
	TwoThird = 2.0 / 3.0
	THDT     = 4.37526908801129966e-3

	// Earth flattening (WGS-72).
	F = 1.0 / 298.26

	// Earth rotation per sidereal day.
	OmegaE = 1.00273790934

	// Astronomical unit in kilometers (IAU 2012 Resolution B2).
	AU = 1.49597870700e8

	SecondsPerDay = 86400.0
	MinutesPerDay = 1440.0
	HoursPerDay   = 24.0

	A3OVK2 = -XJ3 / CK2 * AE * AE * AE
)

var (
	// XKE is 60.0 / sqrt(XKMPER^3 / MU).
	XKE = 60.0 / math.Sqrt(XKMPER*XKMPER*XKMPER/MU)

	// QOMS2T is ((Q0 - S0) / XKMPER)^4.
	QOMS2T = math.Pow((Q0-S0)/XKMPER, 4.0)
)
