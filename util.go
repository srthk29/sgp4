package sgp4

import (
	"math"
	"strings"
	"unicode"
)

// Mod returns the Euclidean-style positive remainder x - y*floor(x/y).
// When y == 0, x is returned unchanged.
func Mod(x, y float64) float64 {
	if y == 0.0 {
		return x
	}
	return x - y*math.Floor(x/y)
}

// Clamp clamps value to the inclusive range [minVal, maxVal].
// For NaN inputs, minVal is returned.
func Clamp(value, minVal, maxVal float64) float64 {
	if !(value > minVal) {
		return minVal
	}
	if value > maxVal {
		return maxVal
	}
	return value
}

// WrapNegPosPI wraps an angle in radians into [-pi, pi).
func WrapNegPosPI(a float64) float64 {
	return Mod(a+PI, TwoPI) - PI
}

// WrapTwoPI wraps an angle in radians into [0, 2*pi).
func WrapTwoPI(a float64) float64 {
	return Mod(a, TwoPI)
}

// WrapNegPos180 wraps an angle in degrees into [-180, 180).
func WrapNegPos180(a float64) float64 {
	return Mod(a+180.0, 360.0) - 180.0
}

// Wrap360 wraps an angle in degrees into [0, 360).
func Wrap360(a float64) float64 {
	return Mod(a, 360.0)
}

// DegreesToRadians converts degrees to radians.
func DegreesToRadians(degrees float64) float64 {
	return degrees * PI / 180.0
}

// RadiansToDegrees converts radians to degrees.
func RadiansToDegrees(radians float64) float64 {
	return radians * 180.0 / PI
}

// AcTan computes the four-quadrant inverse tangent matching the SGP4 reference implementation.
func AcTan(sinx, cosx float64) float64 {
	if cosx == 0.0 {
		if sinx > 0.0 {
			return PI / 2.0
		}
		return 3.0 * PI / 2.0
	}
	if cosx > 0.0 {
		return math.Atan(sinx / cosx)
	}
	return PI + math.Atan(sinx/cosx)
}

// TrimLeft removes leading whitespace from s.
func TrimLeft(s string) string {
	return strings.TrimLeftFunc(s, unicode.IsSpace)
}

// TrimRight removes trailing whitespace from s.
func TrimRight(s string) string {
	return strings.TrimRightFunc(s, unicode.IsSpace)
}

// Trim removes leading and trailing whitespace from s.
func Trim(s string) string {
	return strings.TrimSpace(s)
}
