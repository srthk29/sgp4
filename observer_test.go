package sgp4

import (
	"errors"
	"math"
	"testing"
)

func TestObserverLookAngle(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		dt := mustDTFull(t, 2020, 1, 1, 12, 0, 0, 0)
		obs := NewObserver(40.0, -105.0, 1.6)
		eci := NewEciFromLatLonAlt(dt, 40.1, -105.2, 500.0)

		look, err := obs.GetLookAngle(eci)
		if err != nil {
			t.Fatalf("GetLookAngle: %v", err)
		}
		if look.Azimuth < 0.0 || look.Azimuth >= 2.0*PI {
			t.Fatalf("azimuth out of range: %v", look.Azimuth)
		}
		if look.Elevation < -PI/2.0 || look.Elevation > PI/2.0 {
			t.Fatalf("elevation out of range: %v", look.Elevation)
		}
		if look.Range <= 0.0 {
			t.Fatalf("expected positive range, got %v", look.Range)
		}
	})
	t.Run("ZeroRangeErrors", func(t *testing.T) {
		dt := mustDTFull(t, 2020, 1, 1, 12, 0, 0, 0)
		obs := NewObserver(0.0, 0.0, 0.0)
		eci := NewEciFromLatLonAlt(dt, 0.0, 0.0, 0.0)

		_, err := obs.GetLookAngle(eci)
		if _, ok := errors.AsType[*SatelliteError](err); !ok {
			t.Fatalf("expected *SatelliteError, got %T (%v)", err, err)
		}
	})
	t.Run("NanPositionErrors", func(t *testing.T) {
		dt := mustDTFull(t, 2020, 1, 1, 12, 0, 0, 0)
		obs := NewObserver(0.0, 0.0, 0.0)
		eci := NewEci(dt, NewVector3(math.NaN(), 0.0, 0.0), Vector{})

		_, err := obs.GetLookAngle(eci)
		if _, ok := errors.AsType[*SatelliteError](err); !ok {
			t.Fatalf("expected *SatelliteError, got %T (%v)", err, err)
		}
	})
}
