package sgp4

import (
	"errors"
	"strings"
	"testing"
)

const (
	validTleLine1 = "1 00005U 58002B   00179.78495062  .00000023  00000-0  28098-4 0  4753"
	validTleLine2 = "2 00005  34.2682 348.7242 1859667 331.7664  19.3264 10.82419157413667"
)

func assertTleError(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected *TleError, got nil", context)
	}
	if _, ok := errors.AsType[*TleError](err); !ok {
		t.Fatalf("%s: expected *TleError, got %T (%v)", context, err, err)
	}
}

func replaceSatNum(line, satNum string) string {
	return line[:2] + satNum + line[7:]
}

func makeTleWithSatNum(satNum string) (*Tle, error) {
	return NewTle(replaceSatNum(validTleLine1, satNum), replaceSatNum(validTleLine2, satNum))
}

func TestTleConstruction(t *testing.T) {
	t.Run("ValidTwoLine", func(t *testing.T) {
		tle, err := NewTle(validTleLine1, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.NoradNumber() != 5 {
			t.Fatalf("got %d, want 5", tle.NoradNumber())
		}
	})
	t.Run("ValidWithName", func(t *testing.T) {
		tle, err := NewNamedTle("TEST SAT", validTleLine1, validTleLine2)
		if err != nil {
			t.Fatalf("NewNamedTle: %v", err)
		}
		if tle.Name() != "TEST SAT" || tle.NoradNumber() != 5 {
			t.Fatalf("got %q %d", tle.Name(), tle.NoradNumber())
		}
	})
	t.Run("InvalidLineLengthLine1", func(t *testing.T) {
		_, err := NewTle("1 00005", validTleLine2)
		assertTleError(t, err, "short line 1")
	})
	t.Run("InvalidLineLengthLine2", func(t *testing.T) {
		_, err := NewTle(validTleLine1, "2 00005")
		assertTleError(t, err, "short line 2")
	})
	t.Run("WrongLine1Prefix", func(t *testing.T) {
		bad := "2" + validTleLine1[1:]
		_, err := NewTle(bad, validTleLine2)
		assertTleError(t, err, "wrong line 1 prefix")
	})
	t.Run("WrongLine2Prefix", func(t *testing.T) {
		bad := "1" + validTleLine2[1:]
		_, err := NewTle(validTleLine1, bad)
		assertTleError(t, err, "wrong line 2 prefix")
	})
	t.Run("NORADNumberMismatch", func(t *testing.T) {
		bad := validTleLine2[:2] + "9" + validTleLine2[3:]
		_, err := NewTle(validTleLine1, bad)
		assertTleError(t, err, "norad mismatch")
	})
}

func TestTleAlpha5(t *testing.T) {
	t.Run("DecodesLeadingLetter", func(t *testing.T) {
		tle, err := makeTleWithSatNum("E8493")
		if err != nil {
			t.Fatalf("makeTleWithSatNum: %v", err)
		}
		if tle.NoradNumber() != 148493 {
			t.Fatalf("got %d, want 148493", tle.NoradNumber())
		}
	})
	t.Run("DecodesDocumentedExamples", func(t *testing.T) {
		examples := []struct {
			satNum string
			want   uint32
		}{
			{"A0000", 100000},
			{"E8493", 148493},
			{"J2931", 182931},
			{"P4018", 234018},
			{"W1928", 301928},
			{"Z9999", 339999},
		}
		for _, ex := range examples {
			tle, err := makeTleWithSatNum(ex.satNum)
			if err != nil {
				t.Fatalf("satNum %s: %v", ex.satNum, err)
			}
			if tle.NoradNumber() != ex.want {
				t.Fatalf("satNum %s: got %d, want %d", ex.satNum, tle.NoradNumber(), ex.want)
			}
		}
	})
	t.Run("NameFallsBackToField", func(t *testing.T) {
		tle, err := makeTleWithSatNum("E8493")
		if err != nil {
			t.Fatalf("makeTleWithSatNum: %v", err)
		}
		if tle.Name() != "E8493" {
			t.Fatalf("got %q, want E8493", tle.Name())
		}
	})
	t.Run("RejectsInvalidAlpha5", func(t *testing.T) {
		for _, bad := range []string{"I8493", "O8493", "e8493", "E84A3", "E84 3", "8E493"} {
			_, err := makeTleWithSatNum(bad)
			assertTleError(t, err, bad)
		}
	})
	t.Run("RejectsMismatchedSatNums", func(t *testing.T) {
		_, err := NewTle(replaceSatNum(validTleLine1, "E8493"), replaceSatNum(validTleLine2, "A8493"))
		assertTleError(t, err, "mismatched alpha5")
	})
	t.Run("NumericFieldStillRejectsLetters", func(t *testing.T) {
		bad := validTleLine1[:18] + "X" + validTleLine1[19:]
		_, err := NewTle(bad, validTleLine2)
		assertTleError(t, err, "letter in epoch year")
	})
}

func TestTleEpochAndFields(t *testing.T) {
	t.Run("YearBefore57", func(t *testing.T) {
		tle, err := NewTle(validTleLine1, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.Epoch().Year() != 2000 {
			t.Fatalf("got %d, want 2000", tle.Epoch().Year())
		}
		if tle.Epoch().Month() != 6 || tle.Epoch().Day() != 27 {
			t.Fatalf("got %02d-%02d, want 06-27", tle.Epoch().Month(), tle.Epoch().Day())
		}
	})
	t.Run("YearAfter57And2000s", func(t *testing.T) {
		l1 := "1 04632U 70093B   04031.91070959 -.00000084  00000-0  10000-3 0  9955"
		l2 := "2 04632  11.4628 273.1101 1450506 207.6000 143.9350  1.20231981 44145"
		tle, err := NewTle(l1, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.Epoch().Year() != 2004 {
			t.Fatalf("got %d, want 2004", tle.Epoch().Year())
		}

		l1_1957 := validTleLine1[:18] + "57" + validTleLine1[20:]
		tle57, err := NewTle(l1_1957, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle(57): %v", err)
		}
		if tle57.Epoch().Year() != 1957 {
			t.Fatalf("got %d, want 1957", tle57.Epoch().Year())
		}
	})
	t.Run("YearFieldSpacePadded", func(t *testing.T) {
		l1 := validTleLine1[:18] + " " + validTleLine1[19:]
		tle, err := NewTle(l1, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.Epoch().Year() != 2000 {
			t.Fatalf("got %d, want 2000", tle.Epoch().Year())
		}
	})
	t.Run("YearFieldRejectsTrailingSpace", func(t *testing.T) {
		l1 := validTleLine1[:19] + " " + validTleLine1[20:]
		_, err := NewTle(l1, validTleLine2)
		assertTleError(t, err, "trailing space in year")
	})
	t.Run("DayFieldSpacePadded", func(t *testing.T) {
		l1 := validTleLine1[:20] + "  " + validTleLine1[22:]
		tle, err := NewTle(l1, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.Epoch().Month() != 1 || tle.Epoch().Day() != 9 {
			t.Fatalf("got %02d-%02d, want 01-09", tle.Epoch().Month(), tle.Epoch().Day())
		}
	})
	t.Run("Fields", func(t *testing.T) {
		tle, err := NewTle(validTleLine1, validTleLine2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		assertNear(t, tle.Inclination(true), 34.2682, 1e-4, "Inclination")
		assertNear(t, tle.RightAscendingNode(true), 348.7242, 1e-4, "RAAN")
		assertNear(t, tle.Eccentricity(), 0.1859667, 1e-7, "Eccentricity")
		assertNear(t, tle.ArgumentPerigee(true), 331.7664, 1e-4, "ArgPerigee")
		assertNear(t, tle.MeanAnomaly(true), 19.3264, 1e-4, "MeanAnomaly")
		assertNear(t, tle.MeanMotion(), 10.82419157, 1e-4, "MeanMotion")
		if tle.OrbitNumber() != 41366 {
			t.Fatalf("OrbitNumber got %d, want 41366", tle.OrbitNumber())
		}
		assertNear(t, tle.MeanMotionDt2(), 2.3e-7, 1e-10, "MeanMotionDt2")
		assertNear(t, tle.MeanMotionDdt6(), 0.0, 1e-10, "MeanMotionDdt6")
		assertNear(t, tle.BStar(), 2.8098e-5, 1e-8, "BStar")
		if tle.IntDesignator() != "58002B  " {
			t.Fatalf("IntDesignator got %q", tle.IntDesignator())
		}
		if TleLineLength() != 69 || len(validTleLine1) != 69 || len(validTleLine2) != 69 {
			t.Fatalf("unexpected TleLineLength")
		}
		if !strings.Contains(tle.String(), "Norad Number") {
			t.Fatalf("unexpected String(): %s", tle.String())
		}
	})
	t.Run("EccentricityRejectsSpace", func(t *testing.T) {
		l2 := validTleLine2[:26] + " " + validTleLine2[27:]
		_, err := NewTle(validTleLine1, l2)
		assertTleError(t, err, "space in eccentricity")
	})
	t.Run("BlankOrbitNumber", func(t *testing.T) {
		l2 := validTleLine2[:63] + "     " + validTleLine2[68:]
		tle, err := NewTle(validTleLine1, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if tle.OrbitNumber() != 0 {
			t.Fatalf("got %d, want 0", tle.OrbitNumber())
		}
	})
	t.Run("MultipleTLEs", func(t *testing.T) {
		l1A := "1 04632U 70093B   04031.91070959 -.00000084  00000-0  10000-3 0  9955"
		l2A := "2 04632  11.4628 273.1101 1450506 207.6000 143.9350  1.20231981 44145"
		tle1, err := NewTle(validTleLine1, validTleLine2)
		if err != nil {
			t.Fatalf("tle1: %v", err)
		}
		tle2, err := NewTle(l1A, l2A)
		if err != nil {
			t.Fatalf("tle2: %v", err)
		}
		if tle1.NoradNumber() != 5 || tle2.NoradNumber() != 4632 {
			t.Fatalf("norad mismatch")
		}
		assertNear(t, tle1.Inclination(true), 34.2682, 1e-4, "tle1 inc")
		assertNear(t, tle2.Inclination(true), 11.4628, 1e-4, "tle2 inc")
	})
	t.Run("NegativeBSTAR", func(t *testing.T) {
		l1 := "1 21897U 92011A   06176.02341244 -.00001273  00000-0 -13525-3 0  3044"
		l2 := "2 21897  62.1749 198.0096 7421690 253.0462  20.1561  2.01269994104880"
		tle, err := NewTle(l1, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if !(tle.BStar() < 0.0) {
			t.Fatalf("expected negative BStar, got %v", tle.BStar())
		}
	})
	t.Run("PositiveExponent", func(t *testing.T) {
		l1 := "1 11801U          80230.29629788  .01431103  00000-0  14311-1      13"
		l2 := "2 11801  46.7916 230.4354 7318036  47.4722  10.4117  2.28537848    13"
		tle, err := NewTle(l1, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		assertNear(t, tle.MeanMotionDdt6(), 0.0, 1e-10, "MeanMotionDdt6")
		assertNear(t, tle.BStar(), 0.014311, 1e-6, "BStar")
	})
	t.Run("HighEcc", func(t *testing.T) {
		l1 := "1 23333U 94071A   94305.49999999 -.00172956  26967-3  10000-3 0    15"
		l2 := "2 23333  28.7490   2.3720 9728298  30.4360   1.3500  0.07309491    70"
		tle, err := NewTle(l1, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		assertNear(t, tle.MeanMotion(), 0.07309491, 1e-4, "MeanMotion")
		assertNear(t, tle.Eccentricity(), 0.9728298, 1e-7, "Eccentricity")
	})
}
