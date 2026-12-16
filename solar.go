package sgp4

import "math"

// SolarPosition computes the geocentric ECI position of the Sun.
type SolarPosition struct{}

// FindPosition returns the Sun's ECI position (km) at dt.
func (sp SolarPosition) FindPosition(dt DateTime) Eci {
	return FindSolarPosition(dt)
}

// FindSolarPosition returns the Sun's ECI position (km) at dt.
func FindSolarPosition(dt DateTime) Eci {
	mjd := dt.ToJ1900()
	year := 1900.0 + mjd/365.25
	t := (mjd + solarDeltaEt(year)/SecondsPerDay) / 36525.0
	m := DegreesToRadians(Wrap360(358.47583 + Wrap360(35999.04975*t) - (0.000150+0.0000033*t)*t*t))
	l := DegreesToRadians(Wrap360(279.69668 + Wrap360(36000.76892*t) + 0.0003025*t*t))
	e := 0.01675104 - (0.0000418+0.000000126*t)*t
	c := DegreesToRadians((1.919460-(0.004789+0.000014*t)*t)*math.Sin(m) +
		(0.020094-0.000100*t)*math.Sin(2.0*m) + 0.000293*math.Sin(3.0*m))
	o := DegreesToRadians(Wrap360(259.18 - 1934.142*t))
	lsa := WrapTwoPI(l + c - DegreesToRadians(0.00569-0.00479*math.Sin(o)))
	nu := WrapTwoPI(m + c)
	r := 1.0000002 * (1.0 - e*e) / (1.0 + e*math.Cos(nu))
	eps := DegreesToRadians(23.452294 - (0.0130125+(0.00000164-0.000000503*t)*t)*t + 0.00256*math.Cos(o))
	r *= AU

	pos := NewVector4(r*math.Cos(lsa), r*math.Sin(lsa)*math.Cos(eps), r*math.Sin(lsa)*math.Sin(eps), r)
	return NewEciPosition(dt, pos)
}

func solarDeltaEt(year float64) float64 {
	return 26.465 + 0.747622*(year-1950.0) + 1.886913*math.Sin(TwoPI*(year-1975.0)/33.0)
}
