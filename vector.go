package sgp4

import (
	"fmt"
	"math"
)

// Vector represents a 3D Cartesian vector with an optional fourth component W (typically magnitude).
type Vector struct {
	X float64
	Y float64
	Z float64
	W float64
}

// NewVector3 returns a Vector with W set to 0.
func NewVector3(x, y, z float64) Vector {
	return Vector{X: x, Y: y, Z: z}
}

// NewVector4 returns a Vector with all four components set.
func NewVector4(x, y, z, w float64) Vector {
	return Vector{X: x, Y: y, Z: z, W: w}
}

// Sub returns v - other component-wise for X, Y, Z with W set to 0.
func (v Vector) Sub(other Vector) Vector {
	return Vector{
		X: v.X - other.X,
		Y: v.Y - other.Y,
		Z: v.Z - other.Z,
		W: 0.0,
	}
}

// Magnitude returns the Euclidean norm of (X, Y, Z), ignoring W.
func (v Vector) Magnitude() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
}

// Dot returns the 3D dot product of v and other, ignoring W.
func (v Vector) Dot(other Vector) float64 {
	return v.X*other.X + v.Y*other.Y + v.Z*other.Z
}

// String formats the vector components to 3 decimal places.
func (v Vector) String() string {
	return fmt.Sprintf("X: %9.3f, Y: %9.3f, Z: %9.3f, W: %9.3f", v.X, v.Y, v.Z, v.W)
}
