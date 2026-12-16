package sgp4

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	tleLenLineData = 69
	tleLenLineName = 22

	tle1ColNoradNum       = 2
	tle1LenNoradNum       = 5
	tle1ColIntlDescA      = 9
	tle1LenIntlDescA      = 2
	tle1LenIntlDescB      = 3
	tle1LenIntlDescC      = 3
	tle1ColEpochA         = 18
	tle1LenEpochA         = 2
	tle1ColEpochB         = 20
	tle1LenEpochB         = 12
	tle1ColMeanMotionDt2  = 33
	tle1LenMeanMotionDt2  = 10
	tle1ColMeanMotionDdt6 = 44
	tle1LenMeanMotionDdt6 = 8
	tle1ColBStar          = 53
	tle1LenBStar          = 8

	tle2ColNoradNum     = 2
	tle2LenNoradNum     = 5
	tle2ColInclination  = 8
	tle2LenInclination  = 8
	tle2ColRaAscendNode = 17
	tle2LenRaAscendNode = 8
	tle2ColEccentricity = 26
	tle2LenEccentricity = 7
	tle2ColArgPerigee   = 34
	tle2LenArgPerigee   = 8
	tle2ColMeanAnomaly  = 43
	tle2LenMeanAnomaly  = 8
	tle2ColMeanMotion   = 52
	tle2LenMeanMotion   = 11
	tle2ColRevAtEpoch   = 63
	tle2LenRevAtEpoch   = 5

	alpha5Prefixes          = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	alpha5FirstLeadingValue = 10
	alpha5TailScale         = 10000
)

// Tle represents a parsed Two-Line Element set (or CelesTrak CSV entry) for a satellite.
type Tle struct {
	name            string
	lineOne         string
	lineTwo         string
	intDesignator   string
	epoch           DateTime
	meanMotionDt2   float64
	meanMotionDdt6  float64
	bstar           float64
	inclination     float64
	rightAscension  float64
	eccentricity    float64
	argumentPerigee float64
	meanAnomaly     float64
	meanMotion      float64
	noradNumber     uint32
	orbitNumber     uint32
}

// NewTle parses a two-line element set, falling back to the NORAD field as the satellite name.
func NewTle(lineOne, lineTwo string) (*Tle, error) {
	return NewNamedTle("", lineOne, lineTwo)
}

// NewNamedTle parses a two-line element set with an explicit satellite name.
func NewNamedTle(name, lineOne, lineTwo string) (*Tle, error) {
	t := &Tle{
		name:    name,
		lineOne: lineOne,
		lineTwo: lineTwo,
	}
	if err := t.initialise(); err != nil {
		return nil, err
	}
	return t, nil
}

// TleLineLength returns the expected character length of a TLE line (69).
func TleLineLength() int {
	return tleLenLineData
}

// Name returns the satellite name.
func (t *Tle) Name() string { return t.name }

// Line1 returns the raw first line of the TLE (empty for CSV-constructed TLEs).
func (t *Tle) Line1() string { return t.lineOne }

// Line2 returns the raw second line of the TLE (empty for CSV-constructed TLEs).
func (t *Tle) Line2() string { return t.lineTwo }

// NoradNumber returns the decoded NORAD catalog number (0..339999, including Alpha-5).
func (t *Tle) NoradNumber() uint32 { return t.noradNumber }

// IntDesignator returns the international designator string.
func (t *Tle) IntDesignator() string { return t.intDesignator }

// Epoch returns the TLE epoch in UTC.
func (t *Tle) Epoch() DateTime { return t.epoch }

// MeanMotionDt2 returns the first time derivative of mean motion divided by 2 (rev/day^2).
func (t *Tle) MeanMotionDt2() float64 { return t.meanMotionDt2 }

// MeanMotionDdt6 returns the second time derivative of mean motion divided by 6 (rev/day^3).
func (t *Tle) MeanMotionDdt6() float64 { return t.meanMotionDdt6 }

// BStar returns the BSTAR drag term (1/Earth radii).
func (t *Tle) BStar() float64 { return t.bstar }

// Inclination returns the orbital inclination in degrees (if inDegrees) or radians.
func (t *Tle) Inclination(inDegrees bool) float64 {
	if inDegrees {
		return t.inclination
	}
	return DegreesToRadians(t.inclination)
}

// RightAscendingNode returns the right ascension of ascending node in degrees or radians.
func (t *Tle) RightAscendingNode(inDegrees bool) float64 {
	if inDegrees {
		return t.rightAscension
	}
	return DegreesToRadians(t.rightAscension)
}

// Eccentricity returns the orbital eccentricity.
func (t *Tle) Eccentricity() float64 { return t.eccentricity }

// ArgumentPerigee returns the argument of perigee in degrees or radians.
func (t *Tle) ArgumentPerigee(inDegrees bool) float64 {
	if inDegrees {
		return t.argumentPerigee
	}
	return DegreesToRadians(t.argumentPerigee)
}

// MeanAnomaly returns the mean anomaly in degrees or radians.
func (t *Tle) MeanAnomaly(inDegrees bool) float64 {
	if inDegrees {
		return t.meanAnomaly
	}
	return DegreesToRadians(t.meanAnomaly)
}

// MeanMotion returns the mean motion in revolutions per day.
func (t *Tle) MeanMotion() float64 { return t.meanMotion }

// OrbitNumber returns the revolution number at epoch.
func (t *Tle) OrbitNumber() uint32 { return t.orbitNumber }

// String returns a human-readable summary of the TLE fields.
func (t *Tle) String() string {
	return fmt.Sprintf(
		"Norad Number:         %d\n"+
			"Int. Designator:      %s\n"+
			"Epoch:                %s\n"+
			"Orbit Number:         %d\n"+
			"Mean Motion Dt2:      %12.8f\n"+
			"Mean Motion Ddt6:     %12.8f\n"+
			"Eccentricity:         %12.8f\n"+
			"BStar:                %12.8f\n"+
			"Inclination:          %12.8f\n"+
			"Right Ascending Node: %12.8f\n"+
			"Argument Perigee:     %12.8f\n"+
			"Mean Anomaly:         %12.8f\n"+
			"Mean Motion:          %12.8f\n",
		t.NoradNumber(),
		t.IntDesignator(),
		t.Epoch().String(),
		t.OrbitNumber(),
		t.MeanMotionDt2(),
		t.MeanMotionDdt6(),
		t.Eccentricity(),
		t.BStar(),
		t.Inclination(true),
		t.RightAscendingNode(true),
		t.ArgumentPerigee(true),
		t.MeanAnomaly(true),
		t.MeanMotion(),
	)
}

func (t *Tle) initialise() error {
	if len(t.lineOne) != tleLenLineData {
		return &TleError{Message: "Invalid length for line one"}
	}
	if len(t.lineTwo) != tleLenLineData {
		return &TleError{Message: "Invalid length for line two"}
	}
	if t.lineOne[0] != '1' {
		return &TleError{Message: "Invalid line beginning for line one"}
	}
	if t.lineTwo[0] != '2' {
		return &TleError{Message: "Invalid line beginning for line two"}
	}

	satField1 := t.lineOne[tle1ColNoradNum : tle1ColNoradNum+tle1LenNoradNum]
	satField2 := t.lineTwo[tle2ColNoradNum : tle2ColNoradNum+tle2LenNoradNum]

	satNumber1, isAlpha5, err := decodeAlpha5NoradNumber(satField1)
	if err != nil {
		return err
	}
	if !isAlpha5 {
		satNumber1, err = extractInteger(satField1)
		if err != nil {
			return err
		}
	}

	satNumber2, isAlpha5, err := decodeAlpha5NoradNumber(satField2)
	if err != nil {
		return err
	}
	if !isAlpha5 {
		satNumber2, err = extractInteger(satField2)
		if err != nil {
			return err
		}
	}

	if satNumber1 != satNumber2 {
		return &TleError{Message: "Satellite numbers do not match"}
	}

	t.noradNumber = satNumber1
	if t.name == "" {
		t.name = satField1
	}

	t.intDesignator = t.lineOne[tle1ColIntlDescA : tle1ColIntlDescA+tle1LenIntlDescA+tle1LenIntlDescB+tle1LenIntlDescC]

	year, err := extractInteger(t.lineOne[tle1ColEpochA : tle1ColEpochA+tle1LenEpochA])
	if err != nil {
		return err
	}
	day, err := extractDouble(t.lineOne[tle1ColEpochB:tle1ColEpochB+tle1LenEpochB], 4)
	if err != nil {
		return err
	}
	t.meanMotionDt2, err = extractDouble(t.lineOne[tle1ColMeanMotionDt2:tle1ColMeanMotionDt2+tle1LenMeanMotionDt2], 2)
	if err != nil {
		return err
	}
	t.meanMotionDdt6, err = extractExponential(t.lineOne[tle1ColMeanMotionDdt6 : tle1ColMeanMotionDdt6+tle1LenMeanMotionDdt6])
	if err != nil {
		return err
	}
	t.bstar, err = extractExponential(t.lineOne[tle1ColBStar : tle1ColBStar+tle1LenBStar])
	if err != nil {
		return err
	}

	t.inclination, err = extractDouble(t.lineTwo[tle2ColInclination:tle2ColInclination+tle2LenInclination], 4)
	if err != nil {
		return err
	}
	t.rightAscension, err = extractDouble(t.lineTwo[tle2ColRaAscendNode:tle2ColRaAscendNode+tle2LenRaAscendNode], 4)
	if err != nil {
		return err
	}
	t.eccentricity, err = extractDouble(t.lineTwo[tle2ColEccentricity:tle2ColEccentricity+tle2LenEccentricity], -1)
	if err != nil {
		return err
	}
	t.argumentPerigee, err = extractDouble(t.lineTwo[tle2ColArgPerigee:tle2ColArgPerigee+tle2LenArgPerigee], 4)
	if err != nil {
		return err
	}
	t.meanAnomaly, err = extractDouble(t.lineTwo[tle2ColMeanAnomaly:tle2ColMeanAnomaly+tle2LenMeanAnomaly], 4)
	if err != nil {
		return err
	}
	t.meanMotion, err = extractDouble(t.lineTwo[tle2ColMeanMotion:tle2ColMeanMotion+tle2LenMeanMotion], 3)
	if err != nil {
		return err
	}
	t.orbitNumber, err = extractInteger(t.lineTwo[tle2ColRevAtEpoch : tle2ColRevAtEpoch+tle2LenRevAtEpoch])
	if err != nil {
		return err
	}

	if year < 57 {
		year += 2000
	} else {
		year += 1900
	}

	epoch, err := NewDateTimeFromDOY(int(year), day)
	if err != nil {
		return &TleError{Message: err.Error()}
	}
	t.epoch = epoch
	return nil
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func parseDigits(text, description string) (uint32, error) {
	if len(text) == 0 {
		return 0, &TleError{Message: description}
	}
	var val uint64
	for i := 0; i < len(text); i++ {
		c := text[i]
		if !isASCIIDigit(c) {
			return 0, &TleError{Message: description}
		}
		val = val*10 + uint64(c-'0')
		if val > math.MaxUint32 {
			return 0, &TleError{Message: description}
		}
	}
	return uint32(val), nil
}

func decodeAlpha5NoradNumber(field string) (uint32, bool, error) {
	if len(field) == 0 || field[0] < 'A' || field[0] > 'Z' {
		return 0, false, nil
	}

	idx := strings.IndexByte(alpha5Prefixes, field[0])
	if idx < 0 {
		return 0, false, &TleError{Message: "Unsupported Alpha-5 satellite number prefix"}
	}
	if len(field) != tle1LenNoradNum {
		return 0, false, &TleError{Message: "Invalid length for Alpha-5 satellite number"}
	}

	tail, err := parseDigits(field[1:], "Invalid Alpha-5 satellite number")
	if err != nil {
		return 0, false, err
	}

	leading := uint32(alpha5FirstLeadingValue + idx)
	return leading*alpha5TailScale + tail, true, nil
}

func extractInteger(str string) (uint32, error) {
	firstDigit := -1
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			firstDigit = i
			break
		}
	}
	if firstDigit < 0 {
		return 0, nil
	}
	return parseDigits(str[firstDigit:], "Unexpected non digit")
}

func extractDouble(str string, pointPos int) (float64, error) {
	var b strings.Builder
	b.Grow(len(str) + 2)
	foundDigit := false

	for i := 0; i < len(str); i++ {
		ch := str[i]
		if pointPos >= 0 && i < pointPos-1 {
			done := false
			if i == 0 && (ch == '-' || ch == '+') {
				b.WriteByte(ch)
				done = true
			}
			if !done {
				if isASCIIDigit(ch) {
					foundDigit = true
					b.WriteByte(ch)
				} else if foundDigit {
					return 0, &TleError{Message: "Unexpected non digit"}
				} else if ch != ' ' {
					return 0, &TleError{Message: "Invalid character"}
				}
			}
		} else if pointPos >= 0 && i == pointPos-1 {
			if b.Len() == 0 {
				b.WriteByte('0')
			}
			if ch == '.' {
				b.WriteByte(ch)
			} else {
				return 0, &TleError{Message: "Failed to find decimal point"}
			}
		} else {
			if i == 0 && pointPos == -1 {
				b.WriteString("0.")
			}
			if isASCIIDigit(ch) {
				b.WriteByte(ch)
			} else {
				return 0, &TleError{Message: "Invalid digit"}
			}
		}
	}

	val, err := strconv.ParseFloat(b.String(), 64)
	if err != nil {
		return 0, &TleError{Message: "Failed to convert value to double"}
	}
	return val, nil
}

func extractExponential(str string) (float64, error) {
	var b strings.Builder
	b.Grow(len(str) + 3)

	for i := 0; i < len(str); i++ {
		ch := str[i]
		if i == 0 {
			if ch == '-' || ch == '+' || ch == ' ' {
				if ch == '-' {
					b.WriteByte(ch)
				}
				b.WriteString("0.")
			} else {
				return 0, &TleError{Message: "Invalid sign"}
			}
		} else if i == len(str)-2 {
			if ch == '-' || ch == '+' {
				b.WriteByte('e')
				b.WriteByte(ch)
			} else {
				return 0, &TleError{Message: "Invalid exponential sign"}
			}
		} else {
			if isASCIIDigit(ch) {
				b.WriteByte(ch)
			} else {
				return 0, &TleError{Message: "Invalid digit"}
			}
		}
	}

	val, err := strconv.ParseFloat(b.String(), 64)
	if err != nil {
		return 0, &TleError{Message: "Failed to convert value to double"}
	}
	return val, nil
}

// TleFromCsv parses a single CelesTrak CSV data line (17 comma-separated columns, no header).
// Line1() and Line2() on the returned Tle are empty strings.
func TleFromCsv(csvLine string) (*Tle, error) {
	const expectedFields = 17
	trimmed := strings.TrimSuffix(csvLine, "\r")
	fields := strings.Split(trimmed, ",")
	if len(fields) != expectedFields {
		return nil, &TleError{Message: "Invalid CSV field count"}
	}

	name := fields[0]
	intDesignator := fields[1]
	epochStr := fields[2]

	meanMotion, err := parseCsvDouble(fields[3], "mean motion")
	if err != nil {
		return nil, err
	}
	eccentricity, err := parseCsvDouble(fields[4], "eccentricity")
	if err != nil {
		return nil, err
	}
	inclination, err := parseCsvDouble(fields[5], "inclination")
	if err != nil {
		return nil, err
	}
	raan, err := parseCsvDouble(fields[6], "right ascension")
	if err != nil {
		return nil, err
	}
	argPerigee, err := parseCsvDouble(fields[7], "argument of perigee")
	if err != nil {
		return nil, err
	}
	meanAnomaly, err := parseCsvDouble(fields[8], "mean anomaly")
	if err != nil {
		return nil, err
	}
	noradNumber, err := parseCsvUnsigned(fields[11], "norad number")
	if err != nil {
		return nil, err
	}
	orbitNumber, err := parseCsvUnsigned(fields[13], "orbit number")
	if err != nil {
		return nil, err
	}
	bstar, err := parseCsvDouble(fields[14], "bstar")
	if err != nil {
		return nil, err
	}
	meanMotionDt2, err := parseCsvDouble(fields[15], "mean motion dt2")
	if err != nil {
		return nil, err
	}
	meanMotionDdt6, err := parseCsvDouble(fields[16], "mean motion ddt6")
	if err != nil {
		return nil, err
	}

	if !isFinite(meanMotion) || meanMotion <= 0.0 {
		return nil, &TleError{Message: "Invalid CSV mean motion"}
	}
	if !isFinite(eccentricity) || eccentricity < 0.0 || eccentricity >= 1.0 {
		return nil, &TleError{Message: "Invalid CSV eccentricity"}
	}
	if !isFinite(inclination) || inclination < 0.0 || inclination > 180.0 {
		return nil, &TleError{Message: "Invalid CSV inclination"}
	}
	if !isFinite(raan) || !isFinite(argPerigee) || !isFinite(meanAnomaly) {
		return nil, &TleError{Message: "Invalid CSV angle"}
	}
	if !isFinite(bstar) || !isFinite(meanMotionDt2) || !isFinite(meanMotionDdt6) {
		return nil, &TleError{Message: "Invalid CSV drag coefficient"}
	}

	dotPos := strings.LastIndexByte(epochStr, '.')
	dateTimeStr := epochStr
	if dotPos >= 0 {
		dateTimeStr = epochStr[:dotPos]
	}

	year, month, day, hour, minute, second, ok := parseIsoDateTime(dateTimeStr)
	if !ok {
		return nil, &TleError{Message: "Invalid epoch format"}
	}

	microsecond := 0
	if dotPos >= 0 {
		microsecond, ok = parseIsoMicrosecond(epochStr[dotPos+1:])
		if !ok {
			return nil, &TleError{Message: "Invalid epoch format"}
		}
	}

	epoch, err := NewDateTime(year, month, day, hour, minute, second, microsecond)
	if err != nil {
		return nil, &TleError{Message: "Invalid epoch format"}
	}

	return &Tle{
		name:            name,
		intDesignator:   intDesignator,
		epoch:           epoch,
		meanMotionDt2:   meanMotionDt2,
		meanMotionDdt6:  meanMotionDdt6,
		bstar:           bstar,
		inclination:     inclination,
		rightAscension:  raan,
		eccentricity:    eccentricity,
		argumentPerigee: argPerigee,
		meanAnomaly:     meanAnomaly,
		meanMotion:      meanMotion,
		noradNumber:     noradNumber,
		orbitNumber:     orbitNumber,
	}, nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func parseCsvDouble(field, description string) (float64, error) {
	if field == "" || strings.ContainsRune(field, '_') {
		return 0, &TleError{Message: "Invalid CSV value for " + description}
	}
	// Reject leading/trailing whitespace so it matches strict field validation.
	if strings.TrimSpace(field) != field {
		return 0, &TleError{Message: "Invalid trailing characters in CSV " + description}
	}
	val, err := strconv.ParseFloat(field, 64)
	if err != nil {
		return 0, &TleError{Message: "Invalid CSV value for " + description}
	}
	return val, nil
}

func parseCsvUnsigned(field, description string) (uint32, error) {
	if field == "" {
		return 0, &TleError{Message: "Invalid CSV value for " + description}
	}
	val, err := parseDigits(field, "Invalid CSV value for "+description)
	if err != nil {
		return 0, err
	}
	return val, nil
}

func parseIsoMicrosecond(s string) (int, bool) {
	if s == "" {
		return 0, true
	}
	var digits [6]byte
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !isASCIIDigit(c) {
			return 0, false
		}
		if n < 6 {
			digits[n] = c
			n++
		}
	}
	for n < 6 {
		digits[n] = '0'
		n++
	}
	val, err := strconv.Atoi(string(digits[:]))
	if err != nil {
		return 0, false
	}
	return val, true
}

func parseIsoDateTime(s string) (year, month, day, hour, minute, second int, ok bool) {
	delimiters := [5]byte{'-', '-', 'T', ':', ':'}
	var vals [6]int
	pos := 0
	for i := range 6 {
		if pos >= len(s) || !isASCIIDigit(s[pos]) {
			return 0, 0, 0, 0, 0, 0, false
		}
		start := pos
		for pos < len(s) && isASCIIDigit(s[pos]) {
			pos++
		}
		v, err := strconv.Atoi(s[start:pos])
		if err != nil {
			return 0, 0, 0, 0, 0, 0, false
		}
		vals[i] = v
		if i < 5 {
			if pos >= len(s) || s[pos] != delimiters[i] {
				return 0, 0, 0, 0, 0, 0, false
			}
			pos++
		}
	}
	if pos != len(s) {
		return 0, 0, 0, 0, 0, 0, false
	}
	return vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], true
}
