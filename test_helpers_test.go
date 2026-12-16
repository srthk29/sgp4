package sgp4

import (
	"math"
	"testing"
)

func assertNear(t *testing.T, got, want, tol float64, label string) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.15g, want %.15g (tol %.3g, diff %.3g)", label, got, want, tol, math.Abs(got-want))
	}
}

func assertFloatEqual(t *testing.T, got, want float64, label string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %.17g, want %.17g", label, got, want)
	}
}
