package sgp4

import (
	"math"
	"testing"
)

func TestUtilClamp(t *testing.T) {
	t.Run("WithinRange", func(t *testing.T) {
		assertFloatEqual(t, Clamp(0.0, -1.0, 1.0), 0.0, "Clamp(0)")
		assertFloatEqual(t, Clamp(0.5, -1.0, 1.0), 0.5, "Clamp(0.5)")
		assertFloatEqual(t, Clamp(-0.5, -1.0, 1.0), -0.5, "Clamp(-0.5)")
	})
	t.Run("AtBounds", func(t *testing.T) {
		assertFloatEqual(t, Clamp(-1.0, -1.0, 1.0), -1.0, "Clamp(-1)")
		assertFloatEqual(t, Clamp(1.0, -1.0, 1.0), 1.0, "Clamp(1)")
	})
	t.Run("BelowMin", func(t *testing.T) {
		assertFloatEqual(t, Clamp(-2.0, -1.0, 1.0), -1.0, "Clamp(-2)")
	})
	t.Run("AboveMax", func(t *testing.T) {
		assertFloatEqual(t, Clamp(2.0, -1.0, 1.0), 1.0, "Clamp(2)")
	})
	t.Run("NaN", func(t *testing.T) {
		assertFloatEqual(t, Clamp(math.NaN(), -1.0, 1.0), -1.0, "Clamp(NaN)")
	})
}

func TestUtilMod(t *testing.T) {
	t.Run("PositiveDividend", func(t *testing.T) {
		assertFloatEqual(t, Mod(7.0, 3.0), 1.0, "Mod(7,3)")
		assertFloatEqual(t, Mod(10.0, 5.0), 0.0, "Mod(10,5)")
		assertFloatEqual(t, Mod(1.0, 3.0), 1.0, "Mod(1,3)")
	})
	t.Run("NegativeDividend", func(t *testing.T) {
		assertFloatEqual(t, Mod(-3.0, 4.0), 1.0, "Mod(-3,4)")
		assertFloatEqual(t, Mod(-1.0, 3.0), 2.0, "Mod(-1,3)")
		assertFloatEqual(t, Mod(-7.0, 3.0), 2.0, "Mod(-7,3)")
	})
	t.Run("ZeroDivisor", func(t *testing.T) {
		assertFloatEqual(t, Mod(5.0, 0.0), 5.0, "Mod(5,0)")
		assertFloatEqual(t, Mod(-5.0, 0.0), -5.0, "Mod(-5,0)")
	})
	t.Run("LargeValues", func(t *testing.T) {
		assertFloatEqual(t, Mod(360.0, 360.0), 0.0, "Mod(360,360)")
		assertFloatEqual(t, Mod(720.0, 360.0), 0.0, "Mod(720,360)")
		assertFloatEqual(t, Mod(361.0, 360.0), 1.0, "Mod(361,360)")
	})
}

func TestUtilWrapNegPosPI(t *testing.T) {
	t.Run("Zero", func(t *testing.T) {
		assertNear(t, WrapNegPosPI(0.0), 0.0, 1e-10, "0")
	})
	t.Run("WithinRange", func(t *testing.T) {
		assertNear(t, WrapNegPosPI(1.0), 1.0, 1e-10, "1")
		assertNear(t, WrapNegPosPI(-1.0), -1.0, 1e-10, "-1")
	})
	t.Run("AtPI", func(t *testing.T) {
		assertNear(t, WrapNegPosPI(PI), -PI, 1e-10, "PI")
		assertNear(t, WrapNegPosPI(-PI), -PI, 1e-10, "-PI")
	})
	t.Run("BeyondPI", func(t *testing.T) {
		assertNear(t, WrapNegPosPI(2.0*PI), 0.0, 1e-10, "2PI")
		assertNear(t, WrapNegPosPI(-2.0*PI), 0.0, 1e-10, "-2PI")
		assertNear(t, WrapNegPosPI(3.0*PI), -PI, 1e-10, "3PI")
		assertNear(t, WrapNegPosPI(-3.0*PI), -PI, 1e-10, "-3PI")
	})
}

func TestUtilWrapTwoPI(t *testing.T) {
	t.Run("Zero", func(t *testing.T) {
		assertNear(t, WrapTwoPI(0.0), 0.0, 1e-10, "0")
	})
	t.Run("WithinRange", func(t *testing.T) {
		assertNear(t, WrapTwoPI(1.0), 1.0, 1e-10, "1")
	})
	t.Run("AtTwoPI", func(t *testing.T) {
		assertNear(t, WrapTwoPI(TwoPI), 0.0, 1e-10, "2PI")
	})
	t.Run("BeyondTwoPI", func(t *testing.T) {
		assertNear(t, WrapTwoPI(2.0*TwoPI), 0.0, 1e-10, "4PI")
		assertNear(t, WrapTwoPI(3.0*TwoPI), 0.0, 1e-10, "6PI")
	})
	t.Run("Negative", func(t *testing.T) {
		assertNear(t, WrapTwoPI(-1.0), TwoPI-1.0, 1e-10, "-1")
		assertNear(t, WrapTwoPI(-TwoPI), 0.0, 1e-10, "-2PI")
	})
}

func TestUtilWrapNegPos180(t *testing.T) {
	t.Run("Zero", func(t *testing.T) {
		assertFloatEqual(t, WrapNegPos180(0.0), 0.0, "0")
	})
	t.Run("WithinRange", func(t *testing.T) {
		assertFloatEqual(t, WrapNegPos180(90.0), 90.0, "90")
		assertFloatEqual(t, WrapNegPos180(-90.0), -90.0, "-90")
	})
	t.Run("Beyond180", func(t *testing.T) {
		assertFloatEqual(t, WrapNegPos180(360.0), 0.0, "360")
		assertFloatEqual(t, WrapNegPos180(-360.0), 0.0, "-360")
		assertFloatEqual(t, WrapNegPos180(180.0), -180.0, "180")
	})
}

func TestUtilWrap360(t *testing.T) {
	t.Run("Zero", func(t *testing.T) {
		assertFloatEqual(t, Wrap360(0.0), 0.0, "0")
	})
	t.Run("WithinRange", func(t *testing.T) {
		assertFloatEqual(t, Wrap360(180.0), 180.0, "180")
	})
	t.Run("Beyond360", func(t *testing.T) {
		assertFloatEqual(t, Wrap360(360.0), 0.0, "360")
		assertFloatEqual(t, Wrap360(720.0), 0.0, "720")
		assertFloatEqual(t, Wrap360(361.0), 1.0, "361")
	})
	t.Run("Negative", func(t *testing.T) {
		assertFloatEqual(t, Wrap360(-1.0), 359.0, "-1")
		assertFloatEqual(t, Wrap360(-360.0), 0.0, "-360")
	})
}

func TestUtilDegreesRadians(t *testing.T) {
	t.Run("DegreesToRadians_Zero", func(t *testing.T) {
		assertFloatEqual(t, DegreesToRadians(0.0), 0.0, "0")
	})
	t.Run("DegreesToRadians_KnownValues", func(t *testing.T) {
		assertNear(t, DegreesToRadians(90.0), PI/2.0, 1e-10, "90")
		assertNear(t, DegreesToRadians(180.0), PI, 1e-10, "180")
		assertNear(t, DegreesToRadians(270.0), 3.0*PI/2.0, 1e-10, "270")
		assertNear(t, DegreesToRadians(360.0), TwoPI, 1e-10, "360")
	})
	t.Run("DegreesToRadians_Negative", func(t *testing.T) {
		assertNear(t, DegreesToRadians(-90.0), -PI/2.0, 1e-10, "-90")
		assertNear(t, DegreesToRadians(-180.0), -PI, 1e-10, "-180")
	})
	t.Run("RadiansToDegrees_Zero", func(t *testing.T) {
		assertFloatEqual(t, RadiansToDegrees(0.0), 0.0, "0")
	})
	t.Run("RadiansToDegrees_KnownValues", func(t *testing.T) {
		assertNear(t, RadiansToDegrees(PI/2.0), 90.0, 1e-10, "PI/2")
		assertNear(t, RadiansToDegrees(PI), 180.0, 1e-10, "PI")
		assertNear(t, RadiansToDegrees(3.0*PI/2.0), 270.0, 1e-10, "3PI/2")
		assertNear(t, RadiansToDegrees(TwoPI), 360.0, 1e-10, "2PI")
	})
	t.Run("RoundTrip", func(t *testing.T) {
		assertNear(t, RadiansToDegrees(DegreesToRadians(45.0)), 45.0, 1e-10, "45 deg")
		assertNear(t, DegreesToRadians(RadiansToDegrees(PI/3.0)), PI/3.0, 1e-10, "PI/3 rad")
	})
}

func TestUtilAcTan(t *testing.T) {
	t.Run("Quadrant1", func(t *testing.T) {
		assertNear(t, AcTan(1.0, 1.0), PI/4.0, 1e-10, "1,1")
		assertNear(t, AcTan(0.0, 1.0), 0.0, 1e-10, "0,1")
	})
	t.Run("Quadrant2", func(t *testing.T) {
		assertNear(t, AcTan(1.0, -1.0), 3.0*PI/4.0, 1e-10, "1,-1")
	})
	t.Run("Quadrant3", func(t *testing.T) {
		assertNear(t, AcTan(-1.0, -1.0), 5.0*PI/4.0, 1e-10, "-1,-1")
	})
	t.Run("Quadrant4", func(t *testing.T) {
		assertNear(t, AcTan(-1.0, 1.0), -PI/4.0, 1e-10, "-1,1")
	})
	t.Run("CosxZero", func(t *testing.T) {
		assertNear(t, AcTan(1.0, 0.0), PI/2.0, 1e-10, "1,0")
		assertNear(t, AcTan(-1.0, 0.0), 3.0*PI/2.0, 1e-10, "-1,0")
	})
}

func TestUtilTrim(t *testing.T) {
	cases := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		{"LeadingSpaces", TrimLeft, "  hello", "hello"},
		{"TrailingSpaces", TrimRight, "hello  ", "hello"},
		{"BothSpaces", Trim, "  hello  ", "hello"},
		{"NoSpaces", Trim, "hello", "hello"},
		{"AllSpaces", Trim, "   ", ""},
		{"TabsAndNewlines", Trim, "\t\nhello\t\n", "hello"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.fn(tc.in); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
