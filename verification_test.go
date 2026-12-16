package sgp4

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// TestSGP4VerificationTLE reproduces runtest/runtest.cpp against testdata/SGP4-VER.TLE
// and compares every propagated state vector against the C++ reference output in testdata/sgp4_ver_expected.txt.
func TestSGP4VerificationTLE(t *testing.T) {
	tleBytes, err := os.ReadFile(filepath.Join("testdata", "SGP4-VER.TLE"))
	if err != nil {
		t.Fatalf("ReadFile SGP4-VER.TLE: %v", err)
	}
	expectedBytes, err := os.ReadFile(filepath.Join("testdata", "sgp4_ver_expected.txt"))
	if err != nil {
		t.Fatalf("ReadFile sgp4_ver_expected.txt: %v", err)
	}

	var gotLines []string
	scanner := bufio.NewScanner(strings.NewReader(string(tleBytes)))
	gotFirstLine := false
	var line1 string

	for scanner.Scan() {
		line := Trim(scanner.Text())
		if len(line) == 0 || line[0] == '#' {
			gotFirstLine = false
			continue
		}
		if !gotFirstLine {
			if len(line) >= TleLineLength() {
				gotFirstLine = true
				line1 = line
			}
			continue
		}

		gotFirstLine = false
		if len(line) < TleLineLength() {
			continue
		}
		line2 := line[:TleLineLength()]
		start, end, inc := 0.0, 1440.0, 120.0
		if len(line) > 69 {
			tokens := strings.Fields(line[TleLineLength()+1:])
			if len(tokens) >= 3 {
				start, err = strconv.ParseFloat(tokens[0], 64)
				if err != nil {
					t.Fatalf("parse start %q: %v", tokens[0], err)
				}
				end, err = strconv.ParseFloat(tokens[1], 64)
				if err != nil {
					t.Fatalf("parse end %q: %v", tokens[1], err)
				}
				inc, err = strconv.ParseFloat(tokens[2], 64)
				if err != nil {
					t.Fatalf("parse inc %q: %v", tokens[2], err)
				}
			}
		}

		tle, err := NewNamedTle("Test", line1, line2)
		if err != nil {
			t.Fatalf("NewNamedTle: %v", err)
		}
		model, err := NewSGP4(tle)
		if err != nil {
			t.Fatalf("NewSGP4(%d): %v", tle.NoradNumber(), err)
		}

		gotLines = append(gotLines, fmt.Sprintf("%d xx", tle.NoradNumber()))

		current := start
		running := true
		firstRun := true
		for running {
			tsince := current
			if firstRun && current != 0.0 {
				tsince = 0.0
			}

			var pos, vel Vector
			hadError := false
			eci, err := model.FindPosition(tsince)
			if err != nil {
				if decErr, ok := errors.AsType[*DecayedError](err); ok {
					pos = decErr.Position
					vel = decErr.Velocity
					if !firstRun {
						hadError = true
					}
					running = false
				} else if _, ok := errors.AsType[*SatelliteError](err); ok {
					hadError = true
					running = false
				} else {
					t.Fatalf("unexpected error for sat %d at t=%v: %v", tle.NoradNumber(), tsince, err)
				}
			} else {
				pos = eci.Position()
				vel = eci.Velocity()
			}

			if !hadError {
				gotLines = append(gotLines, fmt.Sprintf(
					"%17.8f %16.8f %16.8f %16.8f %14.9f %14.9f %14.9f",
					tsince, pos.X, pos.Y, pos.Z, vel.X, vel.Y, vel.Z,
				))
			}

			if (firstRun && current == 0.0) || !firstRun {
				if current == end {
					running = false
				} else if current+inc > end {
					current = end
				} else {
					current += inc
				}
			}
			firstRun = false
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scanner: %v", err)
	}

	wantLines := strings.Split(strings.TrimRight(string(expectedBytes), "\r\n"), "\n")
	if len(gotLines) != len(wantLines) {
		t.Fatalf("line count mismatch: got %d, want %d", len(gotLines), len(wantLines))
	}

	var maxPosDiff, maxVelDiff float64
	for i := range wantLines {
		if gotLines[i] == wantLines[i] {
			continue
		}
		gFields := strings.Fields(gotLines[i])
		wFields := strings.Fields(wantLines[i])
		if len(gFields) != 7 || len(wFields) != 7 {
			t.Fatalf("line %d mismatch:\n got: %s\nwant: %s", i+1, gotLines[i], wantLines[i])
		}
		for j := range 7 {
			gv, gErr := strconv.ParseFloat(gFields[j], 64)
			wv, wErr := strconv.ParseFloat(wFields[j], 64)
			diff := math.Abs(gv - wv)
			// At tsince up to 1.84e6 minutes, libm/FMA rounding can differ by a few 1e-8 km.
			tol := 1e-7
			if j >= 4 {
				tol = 1e-8
				if diff > maxVelDiff {
					maxVelDiff = diff
				}
			} else if j >= 1 {
				if diff > maxPosDiff {
					maxPosDiff = diff
				}
			}
			if gErr != nil || wErr != nil || diff > tol {
				t.Fatalf("line %d col %d mismatch (diff=%.3e):\n got: %s\nwant: %s", i+1, j+1, diff, gotLines[i], wantLines[i])
			}
		}
	}
	t.Logf("SGP4-VER.TLE (%d lines) max diff: pos=%.3e km, vel=%.3e km/s", len(wantLines), maxPosDiff, maxVelDiff)
}

func TestGeodeticCsvAndRoundTrip(t *testing.T) {
	tles, err := LoadCsvTleFile(filepath.Join("testdata", "geodetic.csv"))
	if err != nil {
		t.Fatalf("LoadCsvTleFile: %v", err)
	}
	if len(tles) == 0 {
		t.Fatalf("expected non-empty geodetic.csv")
	}

	obs := NewObserver(51.5074, -0.1278, 0.05)
	for _, tle := range tles {
		model, err := NewSGP4(tle)
		if err != nil {
			t.Fatalf("NewSGP4(%s): %v", tle.Name(), err)
		}
		for _, tsince := range []float64{0.0, 60.0, 720.0, 1440.0} {
			eci, err := model.FindPosition(tsince)
			if err != nil {
				t.Fatalf("%s t=%v: %v", tle.Name(), tsince, err)
			}
			geo := eci.ToGeodetic()
			roundTrip := NewEciFromGeodetic(eci.DateTime(), geo)
			assertNear(t, roundTrip.Position().X, eci.Position().X, 1e-5, tle.Name()+" roundtrip X")
			assertNear(t, roundTrip.Position().Y, eci.Position().Y, 1e-5, tle.Name()+" roundtrip Y")
			assertNear(t, roundTrip.Position().Z, eci.Position().Z, 1e-5, tle.Name()+" roundtrip Z")

			look, err := obs.GetLookAngle(eci)
			if err != nil {
				t.Fatalf("%s look angle: %v", tle.Name(), err)
			}
			if look.Azimuth < 0 || look.Azimuth >= TwoPI || look.Range <= 0 {
				t.Fatalf("invalid look angle: %+v", look)
			}
		}
	}
}

func TestSolarPositionAndConcurrentPropagation(t *testing.T) {
	dt := mustDTFull(t, 2024, 6, 21, 12, 0, 0, 0)
	sun := (SolarPosition{}).FindPosition(dt)
	distAU := sun.Position().Magnitude() / AU
	if distAU < 0.98 || distAU > 1.03 {
		t.Fatalf("unexpected Sun distance in AU: %v", distAU)
	}

	// Deep-space 12h resonant Molniya orbit to exercise SDP4 integrator under concurrency.
	l1 := "1 08195U 75081A   06176.33215444  .00000099  00000-0  11873-3 0   813"
	l2 := "2 08195  64.1586 279.0717 6877146 264.7651  20.2257  2.00491383225656"
	model := mustSGP4(t, l1, l2)
	obs := NewObserver(40.0, -105.0, 1.6)

	ref, err := model.FindPosition(1440.0)
	if err != nil {
		t.Fatalf("reference FindPosition: %v", err)
	}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 20 {
				tsince := float64((i + g) * 120)
				eci, err := model.FindPosition(tsince)
				if err != nil {
					t.Errorf("concurrent FindPosition(%v): %v", tsince, err)
					return
				}
				if _, err := obs.GetLookAngle(eci); err != nil {
					t.Errorf("concurrent GetLookAngle: %v", err)
					return
				}
			}
		})
	}
	wg.Wait()

	got, err := model.FindPosition(1440.0)
	if err != nil {
		t.Fatalf("post-concurrency FindPosition: %v", err)
	}
	assertNear(t, got.Position().X, ref.Position().X, 1e-12, "concurrent parity X")
	assertNear(t, got.Position().Y, ref.Position().Y, 1e-12, "concurrent parity Y")
	assertNear(t, got.Position().Z, ref.Position().Z, 1e-12, "concurrent parity Z")
}
