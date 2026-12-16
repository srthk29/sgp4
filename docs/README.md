# Verification & Paper Comparison

This document summarizes how `github.com/srthk29/sgp4` compares against:

1. **Spacetrack Report No. 3** ([`../spacetrk.pdf`](../spacetrk.pdf)) — Hoots & Roehrich (December 1980; compiled by T.S. Kelso, December 1988)
2. **Upstream C++ Reference (`dnwrnr/sgp4`)** — C++17 implementation incorporating AIAA-2006-6753 (*Revisiting Spacetrack Report #3*) fixes

---

## 1. Summary of Results

| Benchmark / Suite | Reference | Observed Result in `github.com/srthk29/sgp4` |
|---|---|---|
| `testdata/SGP4-VER.TLE` (699 lines, 34+ cases) | Compiled C++ `dnwrnr/sgp4` `runtest` | **Max velocity diff:** `0.000e+00 km/s` (exact to 9 decimal places)<br>**Max position diff:** `3.001e-08 km` (at `t = 1,844,075` min) |
| `spacetrk.pdf` Sec. 13 SGP4 (`88888`, 0–1440 min) | 36-bit single-precision FORTRAN IV | **Max position diff:** `0.009641 km`<br>**Max velocity diff:** `0.00001119 km/s` |
| `spacetrk.pdf` Sec. 13 SDP4 (`11801`, 0–1440 min) | 36-bit single-precision FORTRAN IV | **Max position diff:** `0.028784 km`<br>**Max velocity diff:** `0.00000367 km/s` |
| Ported unit tests (8 suites) + `geodetic.csv` + concurrency | `dnwrnr/sgp4/tests/*.cpp` | All tests pass under `go test -count=1 -race -cover ./...` (`91.9%` statement coverage) |

---

## 2. Spacetrack Report No. 3 (`spacetrk.pdf`) Sample Test Cases

The original 1980 FORTRAN IV routines were executed on a Honeywell-6000 with 36-bit single-precision floating point (~8 significant digits). As noted in `spacetrk.pdf` Section 13 (p. 79, footnote 1), after a 1-day propagation those printed reference tables retain **5–6 significant digits** of accuracy.

Our Go library (and `dnwrnr/sgp4`) uses IEEE-754 64-bit `float64` precision and modern WGS-72 constants (`globals.go`).

### 2.1 SGP4 Sample Case — Satellite `88888` (`spacetrk.pdf` p. 81 / PDF p. 84)

```text
1 88888U          80275.98708465  .00073094  13844-3  66816-4 0    87
2 88888  72.8435 115.9689 0086731  52.6988 110.5714 16.05824518  1058
```

| `tsince` (min) | Source | X (km) | Y (km) | Z (km) | $\Delta r$ (km) |
|---:|---|---:|---:|---:|---:|
| 0 | `spacetrk.pdf` | 2328.97048951 | -5995.22076416 | 1719.97067261 | — |
| 0 | Go (`sgp4`) | 2328.96975262 | -5995.22051338 | 1719.97297192 | 0.002427 |
| 360 | `spacetrk.pdf` | 2456.10705566 | -6071.93853760 | 1222.89727783 | — |
| 360 | Go (`sgp4`) | 2456.10706534 | -6071.93855503 | 1222.89768554 | 0.000408 |
| 720 | `spacetrk.pdf` | 2567.56195068 | -6112.50384522 | 713.96397400 | — |
| 720 | Go (`sgp4`) | 2567.56229695 | -6112.50383923 | 713.96374435 | 0.000416 |
| 1080 | `spacetrk.pdf` | 2663.09078980 | -6115.48229980 | 196.39640427 | — |
| 1080 | Go (`sgp4`) | 2663.08964352 | -6115.48290885 | 196.40072867 | 0.004515 |
| 1440 | `spacetrk.pdf` | 2742.55133057 | -6079.67144775 | -326.38095856 | — |
| 1440 | Go (`sgp4`) | 2742.55398832 | -6079.67009123 | -326.39012649 | 0.009641 |

| `tsince` (min) | Source | $\dot{X}$ (km/s) | $\dot{Y}$ (km/s) | $\dot{Z}$ (km/s) | $\Delta v$ (km/s) |
|---:|---|---:|---:|---:|---:|
| 0 | `spacetrk.pdf` | 2.91207230 | -0.98341546 | -7.09081703 | — |
| 0 | Go (`sgp4`) | 2.91207328 | -0.98341796 | -7.09081621 | 0.00000280 |
| 360 | `spacetrk.pdf` | 2.67938992 | -0.44829041 | -7.22879231 | — |
| 360 | Go (`sgp4`) | 2.67939004 | -0.44829081 | -7.22879215 | 0.00000045 |
| 720 | `spacetrk.pdf` | 2.44024599 | 0.09810869 | -7.31995916 | — |
| 720 | Go (`sgp4`) | 2.44024575 | 0.09810900 | -7.31995926 | 0.00000041 |
| 1080 | `spacetrk.pdf` | 2.19611958 | 0.65241995 | -7.36282432 | — |
| 1080 | Go (`sgp4`) | 2.19612156 | 0.65241509 | -7.36282415 | 0.00000525 |
| 1440 | `spacetrk.pdf` | 1.94850229 | 1.21106251 | -7.35619372 | — |
| 1440 | Go (`sgp4`) | 1.94849765 | 1.21107268 | -7.35619313 | 0.00001119 |

### 2.2 SDP4 Sample Case — Satellite `11801` (`spacetrk.pdf` p. 82 / PDF p. 85)

```text
1 11801U          80230.29629788  .01431103  00000-0  14311-1      13
2 11801  46.7916 230.4354 7318036  47.4722  10.4117  2.28537848    13
```

| `tsince` (min) | Source | X (km) | Y (km) | Z (km) | $\Delta r$ (km) |
|---:|---|---:|---:|---:|---:|
| 0 | `spacetrk.pdf` | 7473.37066650 | 428.95261765 | 5828.74786377 | — |
| 0 | Go (`sgp4`) | 7473.37102491 | 428.94748312 | 5828.74846783 | 0.005182 |
| 360 | `spacetrk.pdf` | -3305.22537232 | 32410.86328125 | -24697.17675781 | — |
| 360 | Go (`sgp4`) | -3305.22148694 | 32410.84323331 | -24697.16974954 | 0.021590 |
| 720 | `spacetrk.pdf` | 14271.28759766 | 24110.46411133 | -4725.76837158 | — |
| 720 | Go (`sgp4`) | 14271.29083858 | 24110.44309009 | -4725.76320143 | 0.021889 |
| 1080 | `spacetrk.pdf` | -9990.05883789 | 22717.35522461 | -23616.89062501 | — |
| 1080 | Go (`sgp4`) | -9990.05800009 | 22717.34212448 | -23616.88515553 | 0.014221 |
| 1440 | `spacetrk.pdf` | 9787.86975097 | 33753.34667969 | -15030.81176758 | — |
| 1440 | Go (`sgp4`) | 9787.87836256 | 33753.32249667 | -15030.79874625 | 0.028784 |

| `tsince` (min) | Source | $\dot{X}$ (km/s) | $\dot{Y}$ (km/s) | $\dot{Z}$ (km/s) | $\Delta v$ (km/s) |
|---:|---|---:|---:|---:|---:|
| 0 | `spacetrk.pdf` | 5.10715413 | 6.44468284 | -0.18613096 | — |
| 0 | Go (`sgp4`) | 5.10715539 | 6.44468030 | -0.18613330 | 0.00000367 |
| 360 | `spacetrk.pdf` | -1.30113538 | -1.15131518 | -0.28333528 | — |
| 360 | Go (`sgp4`) | -1.30113732 | -1.15131560 | -0.28333582 | 0.00000206 |
| 720 | `spacetrk.pdf` | -0.32050445 | 2.67984074 | -2.08405289 | — |
| 720 | Go (`sgp4`) | -0.32050453 | 2.67984154 | -2.08405435 | 0.00000167 |
| 1080 | `spacetrk.pdf` | -1.01667246 | -2.29026759 | 0.72892364 | — |
| 1080 | Go (`sgp4`) | -1.01667439 | -2.29026798 | 0.72892334 | 0.00000199 |
| 1440 | `spacetrk.pdf` | -1.09425066 | 0.92358845 | -1.52230928 | — |
| 1440 | Go (`sgp4`) | -1.09425155 | 0.92358991 | -1.52231101 | 0.00000243 |

---

## 3. Alignment with `spacetrk.pdf` & AIAA-2006-6753 Fixes

Where `dnwrnr/sgp4` and our Go library intentionally improve upon the 1980 FORTRAN IV listing in `spacetrk.pdf`:

- **64-bit IEEE-754 arithmetic** instead of 36-bit single precision (`XKE`, `QOMS2T`, `PI`, `THDT`).
- **Y2K-safe GMST** (`DateTime.ToGreenwichSiderealTime()`) instead of `THETAG` (`1950`-epoch single-decade adjustment).
- **Singularity guards**: `C3`/`XMCOF` guarded by `Eccentricity > 1e-4`; `XLCOF` guarded near $i = 180^\circ$; `SH` guarded near both $i = 0^\circ$ and $i = 180^\circ$.
- **Kepler solver**: $10^{-12}$ convergence threshold with initial step clamp and second-order Halley step.
- **Osculating eccentricity bounds**: errors when $e \le -0.001$ and clamps to $[10^{-6}, 1 - 10^{-6}]$.
- **Deep-space fixes**:
  - Uses perturbed inclination ($i < 0.2\text{ rad}$) and $2\pi$-quadrant alignment for Lyddane periodics (`SGP4-VER.TLE` sat `04632`).
  - Removes the stateful 30-minute `SAVTSN` periodic cache in `DPPER`.
  - Cleanly restarts the 720-minute `DPSEC` resonance integrator on sign changes or backward steps (`SGP4-VER.TLE` sat `09998`).

---

## 4. `SGP4-VER.TLE` & Unit Test Cross-Verification

- **`TestSGP4VerificationTLE`** ([`../verification_test.go`](../verification_test.go)):
  - Propagates all near-Earth, deep-space, synchronous, 12h resonant, Lyddane, and decayed/invalid cases in [`../testdata/SGP4-VER.TLE`](../testdata/SGP4-VER.TLE) and compares all **699 output lines** against [`../testdata/sgp4_ver_expected.txt`](../testdata/sgp4_ver_expected.txt) (captured from the compiled C++ `dnwrnr/sgp4` `runtest` binary).
  - Observed maximum differences: **`pos = 3.001e-08 km`** (30 micrometers at `t = 1,844,075` min due to 1-ULP `libm` vs Go `math` rounding) and **`vel = 0.000e+00 km/s`**.
  - All 7 decayed / invalid-eccentricity cases produce identical error behavior (`*DecayedError` / `*SatelliteError`).
- **All 8 unit test suites** ported from `dnwrnr/sgp4/tests/` (`util_test.go`, `timespan_test.go`, `vector_test.go`, `datetime_test.go`, `tle_test.go`, `sgp4_test.go`, `observer_test.go`, `csv_test.go`) pass with `go test -count=1 -race -cover ./...` (`91.9%` statement coverage).
