package sgp4

import (
	"errors"
	"math"
	"testing"
)

const (
	tleLine1_00005 = "1 00005U 58002B   00179.78495062  .00000023  00000-0  28098-4 0  4753"
	tleLine2_00005 = "2 00005  34.2682 348.7242 1859667 331.7664  19.3264 10.82419157413667"

	tleLine1_06251 = "1 06251U 62025E   06176.82412014  .00008885  00000-0  12808-3 0  3985"
	tleLine2_06251 = "2 06251  58.0579  54.0425 0030035 139.1568 221.1854 15.56387291  6774"

	tleLine1_28872 = "1 28872U 05037B   05333.02012661  .25992681  00000-0  24476-3 0  1534"
	tleLine2_28872 = "2 28872  96.4736 157.9986 0303955 244.0492 110.6523 16.46015938 10708"

	tleLine1_88888 = "1 88888U          80275.98708465  .00073094  13844-3  66816-4 0    87"
	tleLine2_88888 = "2 88888  72.8435 115.9689 0086731  52.6988 110.5714 16.05824518  1058"
)

func mustSGP4(t *testing.T, l1, l2 string) *SGP4 {
	t.Helper()
	tle, err := NewTle(l1, l2)
	if err != nil {
		t.Fatalf("NewTle: %v", err)
	}
	model, err := NewSGP4(tle)
	if err != nil {
		t.Fatalf("NewSGP4: %v", err)
	}
	return model
}

func TestSGP4Basic(t *testing.T) {
	t.Run("ConstructFromTle", func(t *testing.T) {
		_ = mustSGP4(t, tleLine1_00005, tleLine2_00005)
	})

	t.Run("FindPositionAtZero", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		eci, err := model.FindPosition(0.0)
		if err != nil {
			t.Fatalf("FindPosition: %v", err)
		}
		pos, vel := eci.Position(), eci.Velocity()
		assertNear(t, pos.X, 7022.46529267, 1e-3, "pos.X")
		assertNear(t, pos.Y, -1400.08296756, 1e-3, "pos.Y")
		assertNear(t, pos.Z, 0.03995155, 1e-3, "pos.Z")
		assertNear(t, vel.X, 1.893841015, 1e-6, "vel.X")
		assertNear(t, vel.Y, 6.405893759, 1e-6, "vel.Y")
		assertNear(t, vel.Z, 4.534807250, 1e-6, "vel.Z")
	})

	t.Run("FindPositionAtTsince", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		eci, err := model.FindPosition(360.0)
		if err != nil {
			t.Fatalf("FindPosition: %v", err)
		}
		pos, vel := eci.Position(), eci.Velocity()
		assertNear(t, pos.X, -7154.03120202, 1e-3, "pos.X")
		assertNear(t, pos.Y, -3783.17682504, 1e-3, "pos.Y")
		assertNear(t, pos.Z, -3536.19412294, 1e-3, "pos.Z")
		assertNear(t, vel.X, 4.741887409, 1e-6, "vel.X")
		assertNear(t, vel.Y, -4.151817765, 1e-6, "vel.Y")
		assertNear(t, vel.Z, -2.093935425, 1e-6, "vel.Z")
	})

	t.Run("FindPositionAtMultipleTimes", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		times := []float64{0.0, 360.0, 720.0, 1080.0, 1440.0}
		expectedPos := [][3]float64{
			{7022.46529267, -1400.08296756, 0.03995155},
			{-7154.03120202, -3783.17682504, -3536.19412294},
			{-7134.59340120, 6531.68641334, 3260.27186483},
			{5568.53901181, 4492.06992591, 3863.87641983},
			{-938.55923943, -6268.18748832, -4294.02924751},
		}
		for i, tsince := range times {
			eci, err := model.FindPosition(tsince)
			if err != nil {
				t.Fatalf("t=%v: %v", tsince, err)
			}
			pos := eci.Position()
			assertNear(t, pos.X, expectedPos[i][0], 1e-3, "pos.X")
			assertNear(t, pos.Y, expectedPos[i][1], 1e-3, "pos.Y")
			assertNear(t, pos.Z, expectedPos[i][2], 1e-3, "pos.Z")
		}
	})
}

func TestSGP4Sat6251(t *testing.T) {
	model := mustSGP4(t, tleLine1_06251, tleLine2_06251)

	t.Run("AtZero", func(t *testing.T) {
		eci, err := model.FindPosition(0.0)
		if err != nil {
			t.Fatalf("FindPosition: %v", err)
		}
		pos, vel := eci.Position(), eci.Velocity()
		assertNear(t, pos.X, 3988.31022699, 1e-3, "pos.X")
		assertNear(t, pos.Y, 5498.96657235, 1e-3, "pos.Y")
		assertNear(t, pos.Z, 0.90055879, 1e-3, "pos.Z")
		assertNear(t, vel.X, -3.290032738, 1e-6, "vel.X")
		assertNear(t, vel.Y, 2.357652820, 1e-6, "vel.Y")
		assertNear(t, vel.Z, 6.496623475, 1e-6, "vel.Z")
	})

	t.Run("At120", func(t *testing.T) {
		eci, err := model.FindPosition(120.0)
		if err != nil {
			t.Fatalf("FindPosition: %v", err)
		}
		pos, vel := eci.Position(), eci.Velocity()
		assertNear(t, pos.X, -3935.69800083, 1e-3, "pos.X")
		assertNear(t, pos.Y, 409.10980837, 1e-3, "pos.Y")
		assertNear(t, pos.Z, 5471.33577327, 1e-3, "pos.Z")
		assertNear(t, vel.X, -3.374784183, 1e-6, "vel.X")
		assertNear(t, vel.Y, -6.635211043, 1e-6, "vel.Y")
		assertNear(t, vel.Z, -1.942056221, 1e-6, "vel.Z")
	})
}

func TestSGP4Decayed(t *testing.T) {
	model := mustSGP4(t, tleLine1_28872, tleLine2_28872)
	_, err := model.FindPosition(60.0)
	if _, ok := errors.AsType[*DecayedError](err); !ok {
		t.Fatalf("expected *DecayedError, got %T (%v)", err, err)
	}
}

func TestSGP4HighEcc(t *testing.T) {
	model := mustSGP4(t, tleLine1_88888, tleLine2_88888)
	cases := []struct {
		t    float64
		want [3]float64
	}{
		{0.0, [3]float64{2328.9698, -5995.2205, 1719.9730}},
		{720.0, [3]float64{2567.5623, -6112.5038, 713.9637}},
		{1440.0, [3]float64{2742.5540, -6079.6701, -326.3901}},
	}
	for _, tc := range cases {
		eci, err := model.FindPosition(tc.t)
		if err != nil {
			t.Fatalf("t=%v: %v", tc.t, err)
		}
		pos := eci.Position()
		assertNear(t, pos.X, tc.want[0], 1e-2, "pos.X")
		assertNear(t, pos.Y, tc.want[1], 1e-2, "pos.Y")
		assertNear(t, pos.Z, tc.want[2], 1e-2, "pos.Z")
	}
}

func TestSGP4SetTleAndEciAndMagnitudes(t *testing.T) {
	t.Run("SetTle", func(t *testing.T) {
		tle1, _ := NewTle(tleLine1_00005, tleLine2_00005)
		tle2, _ := NewTle(tleLine1_06251, tleLine2_06251)
		model, _ := NewSGP4(tle1)
		eci1, _ := model.FindPosition(0.0)
		if err := model.SetTle(tle2); err != nil {
			t.Fatalf("SetTle: %v", err)
		}
		eci2, _ := model.FindPosition(0.0)
		assertNear(t, eci1.Position().X, 7022.46529267, 1e-3, "eci1.X")
		assertNear(t, eci2.Position().X, 3988.31022699, 1e-3, "eci2.X")
	})

	t.Run("EciDateTimePositionAndGetDateTime", func(t *testing.T) {
		tle, _ := NewTle(tleLine1_00005, tleLine2_00005)
		model, _ := NewSGP4(tle)
		eci, err := model.FindPositionAt(tle.Epoch())
		if err != nil {
			t.Fatalf("FindPositionAt: %v", err)
		}
		pos := eci.Position()
		assertNear(t, pos.X, 7022.46529267, 1e-3, "pos.X")
		assertNear(t, pos.Y, -1400.08296756, 1e-3, "pos.Y")
		assertNear(t, pos.Z, 0.03995155, 1e-3, "pos.Z")

		eci100, _ := model.FindPosition(100.0)
		dt := eci100.DateTime()
		if dt.Year() != 2000 || dt.Month() != 6 || dt.Day() != 27 {
			t.Fatalf("unexpected DateTime: %s", dt.String())
		}
	})

	t.Run("PositionAndVelocityMagnitude", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		eci, _ := model.FindPosition(0.0)
		posMag := eci.Position().Magnitude()
		velMag := eci.Velocity().Magnitude()
		if posMag <= 0.0 || posMag >= 100000.0 {
			t.Fatalf("unexpected posMag: %v", posMag)
		}
		if velMag <= 0.0 || velMag >= 20.0 {
			t.Fatalf("unexpected velMag: %v", velMag)
		}
	})
}

func TestSGP4ValidationAndAlpha5(t *testing.T) {
	t.Run("NanAndInfTsince", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			_, err := model.FindPosition(bad)
			if _, ok := errors.AsType[*SatelliteError](err); !ok {
				t.Fatalf("tsince=%v: expected *SatelliteError, got %T (%v)", bad, err, err)
			}
		}
	})

	t.Run("LargeTsinceFinite", func(t *testing.T) {
		model := mustSGP4(t, tleLine1_00005, tleLine2_00005)
		eci, err := model.FindPosition(1.0e9)
		if err != nil {
			t.Fatalf("FindPosition(1e9): %v", err)
		}
		p, v := eci.Position(), eci.Velocity()
		for _, x := range []float64{p.X, p.Y, p.Z, v.X, v.Y, v.Z} {
			if !isFinite(x) {
				t.Fatalf("non-finite component: %v", x)
			}
		}
	})

	t.Run("ZeroMeanMotionErrors", func(t *testing.T) {
		l2 := tleLine2_00005[:52] + "00.00000000" + tleLine2_00005[63:]
		tle, err := NewTle(tleLine1_00005, l2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		_, err = NewSGP4(tle)
		if _, ok := errors.AsType[*SatelliteError](err); !ok {
			t.Fatalf("expected *SatelliteError, got %T (%v)", err, err)
		}
	})

	t.Run("DeepSpaceLargeTsinceFinite", func(t *testing.T) {
		l1 := "1 04632U 70093B   04031.91070959 -.00000084  00000-0  10000-3 0  9955"
		l2 := "2 04632  11.4628 273.1101 1450506 207.6000 143.9350  1.20231981 44145"
		model := mustSGP4(t, l1, l2)
		eci, err := model.FindPosition(1.0e6)
		if err != nil {
			t.Fatalf("FindPosition(1e6): %v", err)
		}
		p := eci.Position()
		if !isFinite(p.X) || !isFinite(p.Y) || !isFinite(p.Z) || p.Magnitude() <= 1000.0 {
			t.Fatalf("unexpected deep-space position: %+v", p)
		}
	})

	t.Run("Alpha5UnaffectedBySatNum", func(t *testing.T) {
		alpha5L1 := tleLine1_00005[:2] + "E8493" + tleLine1_00005[7:]
		alpha5L2 := tleLine2_00005[:2] + "E8493" + tleLine2_00005[7:]
		alpha5Tle, err := NewTle(alpha5L1, alpha5L2)
		if err != nil {
			t.Fatalf("NewTle: %v", err)
		}
		if alpha5Tle.NoradNumber() != 148493 {
			t.Fatalf("got %d, want 148493", alpha5Tle.NoradNumber())
		}
		alpha5Model, _ := NewSGP4(alpha5Tle)
		numericModel := mustSGP4(t, tleLine1_00005, tleLine2_00005)

		for _, tsince := range []float64{0.0, 360.0, 720.0, 1440.0} {
			aEci, _ := alpha5Model.FindPosition(tsince)
			nEci, _ := numericModel.FindPosition(tsince)
			assertFloatEqual(t, aEci.Position().X, nEci.Position().X, "pos.X")
			assertFloatEqual(t, aEci.Position().Y, nEci.Position().Y, "pos.Y")
			assertFloatEqual(t, aEci.Position().Z, nEci.Position().Z, "pos.Z")
			assertFloatEqual(t, aEci.Velocity().X, nEci.Velocity().X, "vel.X")
			assertFloatEqual(t, aEci.Velocity().Y, nEci.Velocity().Y, "vel.Y")
			assertFloatEqual(t, aEci.Velocity().Z, nEci.Velocity().Z, "vel.Z")
		}
	})
}
