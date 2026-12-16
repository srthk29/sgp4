package sgp4

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	csvLineGPS       = "GPS BIIR-5  (PRN 22),2000-040A,2026-07-26T04:36:54.986112,2.00558057,.01202129,54.8474,213.6129,302.8892,63.8849,0,U,26407,999,19073,0,.81E-6,0"
	csvLineISS       = "ISS (ZARYA),1998-067A,2026-07-26T09:51:36.701280,15.49181604,.00069412,51.6317,105.9876,339.4731,20.5977,0,U,25544,999,57783,.20165918E-3,.10751E-3,0"
	csvLineAmatBStar = "OSCAR 7 (AO-7),1974-089B,2026-07-26T15:43:46.085664,12.53698736,.00125885,101.9910,221.3137,57.0910,60.8894,0,U,7530,999,36546,.13291256E-3,-.25E-6,0"
)

func TestCsvTleFromCsv(t *testing.T) {
	t.Run("BasicFields", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineGPS)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		if tle.Name() != "GPS BIIR-5  (PRN 22)" || tle.NoradNumber() != 26407 ||
			tle.IntDesignator() != "2000-040A" || tle.OrbitNumber() != 19073 {
			t.Fatalf("unexpected basic metadata")
		}
		assertNear(t, tle.MeanMotion(), 2.00558057, 1e-7, "MeanMotion")
		assertNear(t, tle.Eccentricity(), 0.01202129, 1e-7, "Eccentricity")
		assertNear(t, tle.Inclination(true), 54.8474, 1e-4, "Inclination")
		assertNear(t, tle.RightAscendingNode(true), 213.6129, 1e-4, "RAAN")
		assertNear(t, tle.ArgumentPerigee(true), 302.8892, 1e-4, "ArgPerigee")
		assertNear(t, tle.MeanAnomaly(true), 63.8849, 1e-4, "MeanAnomaly")
		assertNear(t, tle.BStar(), 0.0, 1e-10, "BStar")
		assertNear(t, tle.MeanMotionDt2(), 8.1e-7, 1e-12, "MeanMotionDt2")
		assertNear(t, tle.MeanMotionDdt6(), 0.0, 1e-10, "MeanMotionDdt6")
	})
	t.Run("Epoch", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineGPS)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		ep := tle.Epoch()
		if ep.Year() != 2026 || ep.Month() != 7 || ep.Day() != 26 ||
			ep.Hour() != 4 || ep.Minute() != 36 || ep.Second() != 54 {
			t.Fatalf("unexpected epoch: %s", ep.String())
		}
	})
	t.Run("IssFields", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineISS)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		if tle.Name() != "ISS (ZARYA)" || tle.NoradNumber() != 25544 || tle.OrbitNumber() != 57783 {
			t.Fatalf("unexpected ISS fields")
		}
		assertNear(t, tle.Inclination(true), 51.6317, 1e-4, "Inclination")
		assertNear(t, tle.BStar(), 0.20165918e-3, 1e-9, "BStar")
		assertNear(t, tle.MeanMotionDt2(), 0.10751e-3, 1e-9, "MeanMotionDt2")
	})
	t.Run("NegativeMeanMotionDot", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineAmatBStar)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		assertNear(t, tle.BStar(), 0.13291256e-3, 1e-10, "BStar")
		assertNear(t, tle.MeanMotionDt2(), -0.25e-6, 1e-12, "MeanMotionDt2")
	})
	t.Run("EpochWithoutFractionalSeconds", func(t *testing.T) {
		tle, err := TleFromCsv("TEST SAT,2000-040A,2026-07-26T04:36:54,2.00558057,.01202129,54.8474,213.6129,302.8892,63.8849,0,U,26407,999,19073,0,.81E-6,0")
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		ep := tle.Epoch()
		if ep.Year() != 2026 || ep.Month() != 7 || ep.Day() != 26 ||
			ep.Hour() != 4 || ep.Minute() != 36 || ep.Second() != 54 || ep.Microsecond() != 0 {
			t.Fatalf("unexpected epoch: %s", ep.String())
		}
	})
	t.Run("Line1Line2Empty", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineGPS)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		if tle.Line1() != "" || tle.Line2() != "" {
			t.Fatalf("expected empty Line1/Line2")
		}
	})
	t.Run("RejectsInvalidInputs", func(t *testing.T) {
		invalidLines := []struct {
			name string
			line string
		}{
			{"InvalidFieldCount", "a,b,c"},
			{"InvalidEpoch", "NAME,2000-040A,not-a-date,2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EpochTrailingGarbage", "NAME,2000-040A,2026-07-26T04:36:54xyz,2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EpochOutOfRange", "NAME,2000-040A,99999999999999999999-07-26T04:36:54,2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EpochLeadingSpace", "NAME,2000-040A, 2026-07-26T04:36:54,2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EpochLeadingPlus", "NAME,2000-040A,+2026-07-26T04:36:54,2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"NonNumericMeanMotion", "NAME,2000-040A,2026-07-26T04:36:54,abc,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"TrailingCharsMeanMotion", "NAME,2000-040A,2026-07-26T04:36:54,15.0abc,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"NanMeanMotion", "NAME,2000-040A,2026-07-26T04:36:54,nan,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"ZeroMeanMotion", "NAME,2000-040A,2026-07-26T04:36:54,0.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"NegativeMeanMotion", "NAME,2000-040A,2026-07-26T04:36:54,-2.0,.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EccentricityTooHigh", "NAME,2000-040A,2026-07-26T04:36:54,2.0,1.2,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"EccentricityNegative", "NAME,2000-040A,2026-07-26T04:36:54,2.0,-.01,54.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"InclinationOutOfRange", "NAME,2000-040A,2026-07-26T04:36:54,2.0,.01,200.0,213.0,302.0,63.0,0,U,26407,999,19073,0,.81E-6,0"},
			{"InvalidNoradNumber", "NAME,2000-040A,2026-07-26T04:36:54,2.0,.01,54.0,213.0,302.0,63.0,0,U,26a07,999,19073,0,.81E-6,0"},
		}
		for _, tc := range invalidLines {
			t.Run(tc.name, func(t *testing.T) {
				_, err := TleFromCsv(tc.line)
				assertTleError(t, err, tc.name)
			})
		}
	})
}

func TestCsvTleLoader(t *testing.T) {
	t.Run("LoadFile", func(t *testing.T) {
		csvContent := "OBJECT_NAME,OBJECT_ID,EPOCH,MEAN_MOTION,ECCENTRICITY," +
			"INCLINATION,RA_OF_ASC_NODE,ARG_OF_PERICENTER,MEAN_ANOMALY," +
			"EPHEMERIS_TYPE,CLASSIFICATION_TYPE,NORAD_CAT_ID,ELEMENT_SET_NO," +
			"REV_AT_EPOCH,BSTAR,MEAN_MOTION_DOT,MEAN_MOTION_DDOT\n" +
			"TEST SAT 1,99999A,2026-01-01T00:00:00.000000,15.0,.001,51.6,100.0,200.0,50.0,0,U,99999,999,100,.1E-5,.2E-6,0\n" +
			"TEST SAT 2,99998A,2026-01-01T12:00:00.000000,14.0,.002,52.0,101.0,201.0,51.0,0,U,99998,999,200,.3E-5,.4E-6,0\n"
		path := filepath.Join(t.TempDir(), "sats.csv")
		if err := os.WriteFile(path, []byte(csvContent), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		tles, err := LoadCsvTleFile(path)
		if err != nil {
			t.Fatalf("LoadCsvTleFile: %v", err)
		}
		if len(tles) != 2 || tles[0].NoradNumber() != 99999 || tles[1].NoradNumber() != 99998 ||
			tles[0].Name() != "TEST SAT 1" || tles[1].Name() != "TEST SAT 2" {
			t.Fatalf("unexpected loaded TLEs: %+v", tles)
		}
	})
	t.Run("FileNotFound", func(t *testing.T) {
		tles, err := LoadCsvTleFile("/nonexistent/file.csv")
		if err == nil || len(tles) != 0 {
			t.Fatalf("expected error and empty slice, got len=%d err=%v", len(tles), err)
		}
	})
	t.Run("EmptyFile", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty.csv")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		tles, err := LoadCsvTleFile(path)
		if err != nil || len(tles) != 0 {
			t.Fatalf("expected empty without error, got len=%d err=%v", len(tles), err)
		}
	})
	t.Run("HeaderOnly", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "header.csv")
		if err := os.WriteFile(path, []byte("OBJECT_NAME,OBJECT_ID,EPOCH,MEAN_MOTION\n"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		tles, err := LoadCsvTleFile(path)
		if err != nil || len(tles) != 0 {
			t.Fatalf("expected empty without error, got len=%d err=%v", len(tles), err)
		}
	})
	t.Run("PropagateFromCsv", func(t *testing.T) {
		tle, err := TleFromCsv(csvLineISS)
		if err != nil {
			t.Fatalf("TleFromCsv: %v", err)
		}
		model, err := NewSGP4(tle)
		if err != nil {
			t.Fatalf("NewSGP4: %v", err)
		}
		eci, err := model.FindPosition(60.0)
		if err != nil {
			t.Fatalf("FindPosition: %v", err)
		}
		if eci.Position().X == 0.0 || eci.Position().Y == 0.0 || eci.Position().Magnitude() <= 0.0 {
			t.Fatalf("unexpected ECI position: %+v", eci.Position())
		}
	})
}
