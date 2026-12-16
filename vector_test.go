package sgp4

import (
	"strings"
	"testing"
)

func TestVector(t *testing.T) {
	t.Run("Default", func(t *testing.T) {
		var v Vector
		assertFloatEqual(t, v.X, 0.0, "X")
		assertFloatEqual(t, v.Y, 0.0, "Y")
		assertFloatEqual(t, v.Z, 0.0, "Z")
		assertFloatEqual(t, v.W, 0.0, "W")
	})
	t.Run("ThreeArgs", func(t *testing.T) {
		v := NewVector3(1.0, 2.0, 3.0)
		assertFloatEqual(t, v.X, 1.0, "X")
		assertFloatEqual(t, v.Y, 2.0, "Y")
		assertFloatEqual(t, v.Z, 3.0, "Z")
		assertFloatEqual(t, v.W, 0.0, "W")
	})
	t.Run("FourArgs", func(t *testing.T) {
		v := NewVector4(1.0, 2.0, 3.0, 4.0)
		assertFloatEqual(t, v.X, 1.0, "X")
		assertFloatEqual(t, v.Y, 2.0, "Y")
		assertFloatEqual(t, v.Z, 3.0, "Z")
		assertFloatEqual(t, v.W, 4.0, "W")
	})
	t.Run("Copy", func(t *testing.T) {
		v1 := NewVector4(1.0, 2.0, 3.0, 4.0)
		v2 := v1
		assertFloatEqual(t, v2.X, 1.0, "X")
		assertFloatEqual(t, v2.Y, 2.0, "Y")
		assertFloatEqual(t, v2.Z, 3.0, "Z")
		assertFloatEqual(t, v2.W, 4.0, "W")
	})
	t.Run("Magnitude", func(t *testing.T) {
		assertFloatEqual(t, (Vector{}).Magnitude(), 0.0, "zero")
		assertFloatEqual(t, NewVector3(1, 0, 0).Magnitude(), 1.0, "unit x")
		assertFloatEqual(t, NewVector3(0, 1, 0).Magnitude(), 1.0, "unit y")
		assertFloatEqual(t, NewVector3(0, 0, 1).Magnitude(), 1.0, "unit z")
		assertFloatEqual(t, NewVector3(3, 4, 0).Magnitude(), 5.0, "3-4-5")
		assertFloatEqual(t, NewVector3(1, 2, 2).Magnitude(), 3.0, "1-2-2")
		assertFloatEqual(t, NewVector3(-3, -4, 0).Magnitude(), 5.0, "negative")
		assertFloatEqual(t, NewVector4(1, 0, 0, 999).Magnitude(), 1.0, "ignores w")
	})
	t.Run("Dot", func(t *testing.T) {
		assertFloatEqual(t, NewVector3(1, 0, 0).Dot(NewVector3(0, 1, 0)), 0.0, "orthogonal")
		assertFloatEqual(t, NewVector3(1, 2, 3).Dot(NewVector3(1, 2, 3)), 14.0, "parallel")
		assertFloatEqual(t, NewVector3(1, 2, 3).Dot(NewVector3(4, 5, 6)), 32.0, "known")
		assertFloatEqual(t, NewVector4(1, 0, 0, 999).Dot(NewVector4(1, 0, 0, 999)), 1.0, "ignores w")
	})
	t.Run("Subtract", func(t *testing.T) {
		res := NewVector3(5, 5, 5).Sub(NewVector3(1, 2, 3))
		assertFloatEqual(t, res.X, 4.0, "X")
		assertFloatEqual(t, res.Y, 3.0, "Y")
		assertFloatEqual(t, res.Z, 2.0, "Z")

		resW := NewVector4(1, 1, 1, 5).Sub(NewVector4(0, 0, 0, 3))
		assertFloatEqual(t, resW.W, 0.0, "W is zero")

		resZero := NewVector3(1, 2, 3).Sub(NewVector3(1, 2, 3))
		assertFloatEqual(t, resZero.X, 0.0, "identical X")
		assertFloatEqual(t, resZero.Y, 0.0, "identical Y")
		assertFloatEqual(t, resZero.Z, 0.0, "identical Z")
	})
	t.Run("String", func(t *testing.T) {
		s := NewVector4(1, 2, 3, 4).String()
		for _, sub := range []string{"1.000", "2.000", "3.000", "4.000"} {
			if !strings.Contains(s, sub) {
				t.Fatalf("expected %q in %q", sub, s)
			}
		}
	})
}
