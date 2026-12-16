package sgp4

import (
	"math"
	"sync"
)

type orbitShape int

const (
	orbitShapeNone orbitShape = iota
	orbitShapeResonance
	orbitShapeSynchronous
)

type commonConstants struct {
	cosInclination0     float64
	sinInclination0     float64
	eta                 float64
	t2Coeff             float64
	sinSqInc            float64
	threeCosSqIncMinus1 float64
	sevenCosSqIncMinus1 float64
	ayCoeff             float64
	xlCoeff             float64
	raanDragCoeff       float64
	dragCoeff           float64
	dragCoeff4          float64
	argPerigeeDot       float64
	raanDot             float64
	meanAnomalyDot      float64
}

type nearSpaceConstants struct {
	dragCoeff5           float64
	argPerigeeDragCoeff  float64
	meanAnomalyDragCoeff float64
	deltaMeanAnomaly0    float64
	sinMeanAnomaly0      float64
	d2Coeff              float64
	d3Coeff              float64
	d4Coeff              float64
	t3Coeff              float64
	t4Coeff              float64
	t5Coeff              float64
}

type deepSpaceConstants struct {
	greenwichSiderealTime float64
	lunarMeanAnomaly      float64
	solarMeanAnomaly      float64

	totalSecularEcc        float64
	totalSecularInc        float64
	totalSecularLong       float64
	totalSecularArgPerigee float64
	totalSecularRaAn       float64

	solarEcc2        float64
	solarInc2        float64
	solarLong2       float64
	solarArgPerigee2 float64
	solarRaAn2       float64
	solarEcc3        float64
	solarInc3        float64
	solarLong3       float64
	solarArgPerigee3 float64
	solarRaAn3       float64
	solarLong4       float64
	solarArgPerigee4 float64

	lunarEcc2        float64
	lunarEcc3        float64
	lunarInc2        float64
	lunarInc3        float64
	lunarLong2       float64
	lunarLong3       float64
	lunarLong4       float64
	lunarArgPerigee2 float64
	lunarArgPerigee3 float64
	lunarArgPerigee4 float64
	lunarRaAn2       float64
	lunarRaAn3       float64

	resonanceD2201  float64
	resonanceD2211  float64
	resonanceD3210  float64
	resonanceD3222  float64
	resonanceD4410  float64
	resonanceD4422  float64
	resonanceD5220  float64
	resonanceD5232  float64
	resonanceD5421  float64
	resonanceD5433  float64
	synchronousDel1 float64
	synchronousDel2 float64
	synchronousDel3 float64

	resonancePhaseRate float64
	resonancePhase0    float64
	shape              orbitShape
}

type integratorParams struct {
	resonancePhase      float64
	resonanceMeanMotion float64
	integratorTime      float64
}

// SGP4 implements the Simplified General Perturbations 4 (near-Earth SGP4 and deep-space SDP4) propagator.
// Methods on SGP4 are safe for concurrent use.
type SGP4 struct {
	mu              sync.Mutex
	commonConsts    commonConstants
	nearspaceConsts nearSpaceConstants
	deepspaceConsts deepSpaceConstants
	integrator      integratorParams
	elements        OrbitalElements
	useSimpleModel  bool
	useDeepSpace    bool
}

// NewSGP4 constructs and initializes an SGP4 propagator from a parsed TLE.
func NewSGP4(tle *Tle) (*SGP4, error) {
	s := &SGP4{}
	if err := s.SetTle(tle); err != nil {
		return nil, err
	}
	return s, nil
}

// SetTle re-initializes the propagator with a new TLE.
func (s *SGP4) SetTle(tle *Tle) error {
	oe, err := NewOrbitalElements(tle)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.elements = oe
	return s.initialise()
}

// Elements returns the recovered orbital elements of the current TLE.
func (s *SGP4) Elements() OrbitalElements {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.elements
}

// FindPositionAt propagates the orbit to the given UTC DateTime.
func (s *SGP4) FindPositionAt(dt DateTime) (Eci, error) {
	s.mu.Lock()
	epoch := s.elements.Epoch()
	s.mu.Unlock()
	return s.FindPosition(dt.Sub(epoch).TotalMinutes())
}

// FindPosition propagates the orbit to tsince minutes from epoch.
func (s *SGP4) FindPosition(tsince float64) (Eci, error) {
	if !isFinite(tsince) {
		return Eci{}, &SatelliteError{Message: "Error: (tsince not finite)"}
	}

	s.mu.Lock()
	if s.useDeepSpace {
		eci, err := s.findPositionSDP4Locked(tsince)
		s.mu.Unlock()
		return eci, err
	}
	elements := s.elements
	common := s.commonConsts
	near := s.nearspaceConsts
	simple := s.useSimpleModel
	s.mu.Unlock()

	return findPositionSGP4(tsince, elements, common, near, simple)
}

func (s *SGP4) reset() {
	s.useSimpleModel = false
	s.useDeepSpace = false
	s.commonConsts = commonConstants{}
	s.nearspaceConsts = nearSpaceConstants{}
	s.deepspaceConsts = deepSpaceConstants{}
	s.integrator = integratorParams{}
}

func (s *SGP4) initialise() error {
	s.reset()

	if s.elements.Eccentricity() < 0.0 || s.elements.Eccentricity() > 0.999 {
		return &SatelliteError{Message: "Eccentricity out of range"}
	}
	if s.elements.Inclination() < 0.0 || s.elements.Inclination() > PI {
		return &SatelliteError{Message: "Inclination out of range"}
	}

	recomputeConstants(
		s.elements.Inclination(),
		&s.commonConsts.sinInclination0,
		&s.commonConsts.cosInclination0,
		&s.commonConsts.threeCosSqIncMinus1,
		&s.commonConsts.sinSqInc,
		&s.commonConsts.sevenCosSqIncMinus1,
		&s.commonConsts.xlCoeff,
		&s.commonConsts.ayCoeff,
	)

	cosSqInc := s.commonConsts.cosInclination0 * s.commonConsts.cosInclination0
	eccentricitySq := s.elements.Eccentricity() * s.elements.Eccentricity()
	oneMinusEccSq := 1.0 - eccentricitySq
	sqrtOneMinusEccSq := math.Sqrt(oneMinusEccSq)

	if s.elements.Period() >= 225.0 {
		s.useDeepSpace = true
	} else {
		s.useDeepSpace = false
		s.useSimpleModel = s.elements.Perigee() < 220.0
	}

	densityHeightS := S
	qoms2t := QOMS2T
	if s.elements.Perigee() < 156.0 {
		densityHeightS = s.elements.Perigee() - 78.0
		if s.elements.Perigee() < 98.0 {
			densityHeightS = 20.0
		}
		qoms2t = math.Pow((120.0-densityHeightS)*AE/XKMPER, 4.0)
		densityHeightS = densityHeightS/XKMPER + AE
	}

	inverseSmaMinusS := 1.0 / (s.elements.RecoveredSemiMajorAxis() - densityHeightS)
	s.commonConsts.eta = s.elements.RecoveredSemiMajorAxis() * s.elements.Eccentricity() * inverseSmaMinusS
	etaSquared := s.commonConsts.eta * s.commonConsts.eta
	eccTimesEta := s.elements.Eccentricity() * s.commonConsts.eta
	psiSquared := math.Abs(1.0 - etaSquared)
	atmCoef := qoms2t * math.Pow(inverseSmaMinusS, 4.0)
	atmCoef1 := atmCoef / math.Pow(psiSquared, 3.5)
	dragCoeff2 := atmCoef1 * s.elements.RecoveredMeanMotion() *
		(s.elements.RecoveredSemiMajorAxis()*(1.0+1.5*etaSquared+eccTimesEta*(4.0+etaSquared)) +
			0.75*CK2*inverseSmaMinusS/psiSquared*s.commonConsts.threeCosSqIncMinus1*
				(8.0+3.0*etaSquared*(8.0+etaSquared)))
	s.commonConsts.dragCoeff = s.elements.BStar() * dragCoeff2
	s.commonConsts.dragCoeff4 = 2.0 * s.elements.RecoveredMeanMotion() * atmCoef1 * s.elements.RecoveredSemiMajorAxis() * oneMinusEccSq *
		(s.commonConsts.eta*(2.0+0.5*etaSquared) + s.elements.Eccentricity()*(0.5+2.0*etaSquared) -
			2.0*CK2*inverseSmaMinusS/(s.elements.RecoveredSemiMajorAxis()*psiSquared)*
				(-3.0*s.commonConsts.threeCosSqIncMinus1*(1.0-2.0*eccTimesEta+etaSquared*(1.5-0.5*eccTimesEta))+
					0.75*s.commonConsts.sinSqInc*(2.0*etaSquared-eccTimesEta*(1.0+etaSquared))*
						math.Cos(2.0*s.elements.ArgumentPerigee())))

	recoveredMeanMotion := s.elements.RecoveredMeanMotion()
	recoveredSmaSq := s.elements.RecoveredSemiMajorAxis() * s.elements.RecoveredSemiMajorAxis()
	recoveredSmaFourth := recoveredSmaSq * recoveredSmaSq
	betaCubed := sqrtOneMinusEccSq * oneMinusEccSq
	betaFourth := oneMinusEccSq * oneMinusEccSq
	betaSeventh := betaCubed * betaFourth
	betaEighth := betaFourth * betaFourth
	cos4Inc := cosSqInc * cosSqInc

	s.commonConsts.meanAnomalyDot = recoveredMeanMotion *
		(1.0 + 3.0*CK2*s.commonConsts.threeCosSqIncMinus1/(2.0*recoveredSmaSq*betaCubed) +
			3.0*CK2*CK2*(13.0-78.0*cosSqInc+137.0*cos4Inc)/(16.0*recoveredSmaFourth*betaSeventh))

	s.commonConsts.argPerigeeDot = recoveredMeanMotion *
		(-3.0*CK2*(1.0-5.0*cosSqInc)/(2.0*recoveredSmaSq*betaFourth) +
			3.0*CK2*CK2*(7.0-114.0*cosSqInc+395.0*cos4Inc)/(16.0*recoveredSmaFourth*betaEighth) +
			5.0*CK4*(3.0-36.0*cosSqInc+49.0*cos4Inc)/(4.0*recoveredSmaFourth*betaEighth))

	raanDotFirstOrder := -3.0 * CK2 * recoveredMeanMotion * s.commonConsts.cosInclination0 / (recoveredSmaSq * betaFourth)
	s.commonConsts.raanDot = raanDotFirstOrder +
		recoveredMeanMotion*s.commonConsts.cosInclination0*
			(3.0*CK2*CK2*(4.0-19.0*cosSqInc)/(2.0*recoveredSmaFourth*betaEighth)+
				5.0*CK4*(3.0-7.0*cosSqInc)/(2.0*recoveredSmaFourth*betaEighth))
	s.commonConsts.raanDragCoeff = 3.5 * oneMinusEccSq * raanDotFirstOrder * s.commonConsts.dragCoeff
	s.commonConsts.t2Coeff = 1.5 * s.commonConsts.dragCoeff

	if s.useDeepSpace {
		s.deepspaceConsts.greenwichSiderealTime = s.elements.Epoch().ToGreenwichSiderealTime()
		s.deepSpaceInitialise(
			eccentricitySq,
			s.commonConsts.sinInclination0,
			s.commonConsts.cosInclination0,
			sqrtOneMinusEccSq,
			oneMinusEccSq,
			s.commonConsts.meanAnomalyDot,
			s.commonConsts.argPerigeeDot,
			s.commonConsts.raanDot,
		)
	} else {
		dragCoeff3 := 0.0
		if s.elements.Eccentricity() > 1.0e-4 {
			dragCoeff3 = atmCoef * inverseSmaMinusS * A3OVK2 * s.elements.RecoveredMeanMotion() * AE *
				s.commonConsts.sinInclination0 / s.elements.Eccentricity()
		}

		s.nearspaceConsts.dragCoeff5 = 2.0 * atmCoef1 * s.elements.RecoveredSemiMajorAxis() * oneMinusEccSq *
			(1.0 + 2.75*(etaSquared+eccTimesEta) + eccTimesEta*etaSquared)
		s.nearspaceConsts.argPerigeeDragCoeff = s.elements.BStar() * dragCoeff3 * math.Cos(s.elements.ArgumentPerigee())

		s.nearspaceConsts.meanAnomalyDragCoeff = 0.0
		if s.elements.Eccentricity() > 1.0e-4 {
			s.nearspaceConsts.meanAnomalyDragCoeff = -TwoThird * atmCoef * s.elements.BStar() * AE / eccTimesEta
		}

		s.nearspaceConsts.deltaMeanAnomaly0 = math.Pow(1.0+s.commonConsts.eta*math.Cos(s.elements.MeanAnomaly()), 3.0)
		s.nearspaceConsts.sinMeanAnomaly0 = math.Sin(s.elements.MeanAnomaly())

		if !s.useSimpleModel {
			dragCoeffSq := s.commonConsts.dragCoeff * s.commonConsts.dragCoeff
			s.nearspaceConsts.d2Coeff = 4.0 * s.elements.RecoveredSemiMajorAxis() * inverseSmaMinusS * dragCoeffSq
			d3PreFactor := s.nearspaceConsts.d2Coeff * inverseSmaMinusS * s.commonConsts.dragCoeff / 3.0
			s.nearspaceConsts.d3Coeff = (17.0*s.elements.RecoveredSemiMajorAxis() + densityHeightS) * d3PreFactor
			s.nearspaceConsts.d4Coeff = 0.5 * d3PreFactor * s.elements.RecoveredSemiMajorAxis() * inverseSmaMinusS *
				(221.0*s.elements.RecoveredSemiMajorAxis() + 31.0*densityHeightS) * s.commonConsts.dragCoeff
			s.nearspaceConsts.t3Coeff = s.nearspaceConsts.d2Coeff + 2.0*dragCoeffSq
			s.nearspaceConsts.t4Coeff = 0.25 * (3.0*s.nearspaceConsts.d3Coeff +
				s.commonConsts.dragCoeff*(12.0*s.nearspaceConsts.d2Coeff+10.0*dragCoeffSq))
			s.nearspaceConsts.t5Coeff = 0.2 * (3.0*s.nearspaceConsts.d4Coeff +
				12.0*s.commonConsts.dragCoeff*s.nearspaceConsts.d3Coeff +
				6.0*s.nearspaceConsts.d2Coeff*s.nearspaceConsts.d2Coeff +
				15.0*dragCoeffSq*(2.0*s.nearspaceConsts.d2Coeff+dragCoeffSq))
		}
	}
	return nil
}

func recomputeConstants(
	inclination float64,
	sinInclination0, cosInclination0, threeCosSqIncMinus1, sinSqInc, sevenCosSqIncMinus1, xlCoeff, ayCoeff *float64,
) {
	*sinInclination0 = math.Sin(inclination)
	*cosInclination0 = math.Cos(inclination)

	cosSqInc := (*cosInclination0) * (*cosInclination0)

	*threeCosSqIncMinus1 = 3.0*cosSqInc - 1.0
	*sinSqInc = 1.0 - cosSqInc
	*sevenCosSqIncMinus1 = 7.0*cosSqInc - 1.0

	if math.Abs(*cosInclination0+1.0) > 1.5e-12 {
		*xlCoeff = 0.125 * A3OVK2 * (*sinInclination0) * (3.0 + 5.0*(*cosInclination0)) / (1.0 + (*cosInclination0))
	} else {
		*xlCoeff = 0.125 * A3OVK2 * (*sinInclination0) * (3.0 + 5.0*(*cosInclination0)) / 1.5e-12
	}

	*ayCoeff = 0.25 * A3OVK2 * (*sinInclination0)
}

func findPositionSGP4(
	tsince float64,
	elements OrbitalElements,
	common commonConstants,
	near nearSpaceConstants,
	useSimpleModel bool,
) (Eci, error) {
	inclination := elements.Inclination()

	meanAnomalySecular := elements.MeanAnomaly() + common.meanAnomalyDot*tsince
	argPerigeeSecular := elements.ArgumentPerigee() + common.argPerigeeDot*tsince
	raanSecular := elements.AscendingNode() + common.raanDot*tsince

	argPerigee := argPerigeeSecular
	meanAnomalyPerturbed := meanAnomalySecular

	tsinceSq := tsince * tsince
	raan := raanSecular + common.raanDragCoeff*tsinceSq
	semiMajorAxisDrag := 1.0 - common.dragCoeff*tsince
	eccentricityDrag := elements.BStar() * common.dragCoeff4 * tsince
	meanLongitudeDrag := common.t2Coeff * tsinceSq

	if !useSimpleModel {
		argPerigeeCorrection := near.argPerigeeDragCoeff * tsince
		onePlusEtaCosM := 1.0 + common.eta*math.Cos(WrapTwoPI(meanAnomalySecular))
		meanAnomalyCorrection := near.meanAnomalyDragCoeff *
			(onePlusEtaCosM*onePlusEtaCosM*onePlusEtaCosM - near.deltaMeanAnomaly0)
		combinedCorrection := argPerigeeCorrection + meanAnomalyCorrection

		meanAnomalyPerturbed += combinedCorrection
		argPerigee -= combinedCorrection

		tsinceCubed := tsinceSq * tsince
		tsinceFourth := tsince * tsinceCubed

		semiMajorAxisDrag = semiMajorAxisDrag - near.d2Coeff*tsinceSq -
			near.d3Coeff*tsinceCubed - near.d4Coeff*tsinceFourth
		eccentricityDrag += elements.BStar() * near.dragCoeff5 *
			(math.Sin(WrapTwoPI(meanAnomalyPerturbed)) - near.sinMeanAnomaly0)
		meanLongitudeDrag += near.t3Coeff*tsinceCubed +
			tsinceFourth*(near.t4Coeff+tsince*near.t5Coeff)
	}

	semiMajorAxis := elements.RecoveredSemiMajorAxis() * semiMajorAxisDrag * semiMajorAxisDrag
	eccentricity := elements.Eccentricity() - eccentricityDrag
	meanLongitude := meanAnomalyPerturbed + argPerigee + raan + elements.RecoveredMeanMotion()*meanLongitudeDrag

	if !(eccentricity > -0.001) {
		return Eci{}, &SatelliteError{Message: "Error: (e <= -0.001 or not finite)"}
	} else if eccentricity < 1.0e-6 {
		eccentricity = 1.0e-6
	} else if eccentricity > (1.0 - 1.0e-6) {
		eccentricity = 1.0 - 1.0e-6
	}

	return calculateFinalPositionVelocity(
		elements.Epoch().AddMinutes(tsince),
		eccentricity,
		semiMajorAxis,
		argPerigee,
		meanLongitude,
		raan,
		inclination,
		common.xlCoeff,
		common.ayCoeff,
		common.threeCosSqIncMinus1,
		common.sinSqInc,
		common.sevenCosSqIncMinus1,
		common.cosInclination0,
		common.sinInclination0,
	)
}

func (s *SGP4) findPositionSDP4Locked(tsince float64) (Eci, error) {
	meanAnomalySecular := s.elements.MeanAnomaly() + s.commonConsts.meanAnomalyDot*tsince
	argPerigeeSecular := s.elements.ArgumentPerigee() + s.commonConsts.argPerigeeDot*tsince
	raanSecular := s.elements.AscendingNode() + s.commonConsts.raanDot*tsince

	tsinceSq := tsince * tsince
	raan := raanSecular + s.commonConsts.raanDragCoeff*tsinceSq
	semiMajorAxisDrag := 1.0 - s.commonConsts.dragCoeff*tsince
	eccentricityDrag := s.elements.BStar() * s.commonConsts.dragCoeff4 * tsince
	meanLongitudeDrag := s.commonConsts.t2Coeff * tsinceSq

	meanMotion := s.elements.RecoveredMeanMotion()
	eccentricityFromEpoch := s.elements.Eccentricity()
	inclination := s.elements.Inclination()

	deepSpaceSecular(
		tsince,
		s.elements,
		s.commonConsts,
		s.deepspaceConsts,
		&s.integrator,
		&meanAnomalySecular,
		&argPerigeeSecular,
		&raan,
		&eccentricityFromEpoch,
		&inclination,
		&meanMotion,
	)

	if !(meanMotion > 0.0) {
		return Eci{}, &SatelliteError{Message: "Error: (xn <= 0.0 or not finite)"}
	}

	smaFactor := XKE / meanMotion
	semiMajorAxis := math.Cbrt(smaFactor*smaFactor) * semiMajorAxisDrag * semiMajorAxisDrag
	eccentricity := eccentricityFromEpoch - eccentricityDrag
	meanAnomaly := meanAnomalySecular + s.elements.RecoveredMeanMotion()*meanLongitudeDrag

	deepSpacePeriodics(tsince, s.deepspaceConsts, &eccentricity, &inclination, &argPerigeeSecular, &raan, &meanAnomaly)

	if inclination < 0.0 {
		inclination = -inclination
		raan += PI
		argPerigeeSecular -= PI
	}

	meanLongitude := meanAnomaly + argPerigeeSecular + raan
	argPerigee := argPerigeeSecular

	if !(eccentricity > -0.001) {
		return Eci{}, &SatelliteError{Message: "Error: (e <= -0.001 or not finite)"}
	} else if eccentricity < 1.0e-6 {
		eccentricity = 1.0e-6
	} else if eccentricity > (1.0 - 1.0e-6) {
		eccentricity = 1.0 - 1.0e-6
	}

	var (
		pSinIncl0, pCosIncl0, pThreeCosSq, pSinSq, pSevenCosSq, pXlCoeff, pAyCoeff float64
	)
	recomputeConstants(
		inclination,
		&pSinIncl0,
		&pCosIncl0,
		&pThreeCosSq,
		&pSinSq,
		&pSevenCosSq,
		&pXlCoeff,
		&pAyCoeff,
	)

	return calculateFinalPositionVelocity(
		s.elements.Epoch().AddMinutes(tsince),
		eccentricity,
		semiMajorAxis,
		argPerigee,
		meanLongitude,
		raan,
		inclination,
		pXlCoeff,
		pAyCoeff,
		pThreeCosSq,
		pSinSq,
		pSevenCosSq,
		pCosIncl0,
		pSinIncl0,
	)
}

func calculateFinalPositionVelocity(
	dt DateTime,
	eccentricity, semiMajorAxis, argPerigee, meanLongitude, raan, inclination float64,
	xlCoeff, ayCoeff, threeCosSqIncMinus1, sinSqInc, sevenCosSqIncMinus1, cosInclination0, sinInclination0 float64,
) (Eci, error) {
	if !isFinite(eccentricity) || !isFinite(semiMajorAxis) || !isFinite(argPerigee) ||
		!isFinite(meanLongitude) || !isFinite(raan) || !isFinite(inclination) {
		return Eci{}, &SatelliteError{Message: "Error: (element not finite)"}
	}

	oneMinusEccSq := 1.0 - eccentricity*eccentricity
	sqrtSemiMajorAxis := math.Sqrt(semiMajorAxis)
	meanMotion := XKE / (semiMajorAxis * sqrtSemiMajorAxis)

	eCosArgPerigee := eccentricity * math.Cos(argPerigee)
	oneOverSmaOneMinusEccSq := 1.0 / (semiMajorAxis * oneMinusEccSq)
	longPeriodCorrection := oneOverSmaOneMinusEccSq * xlCoeff * eCosArgPerigee
	longPeriodAy := oneOverSmaOneMinusEccSq * ayCoeff
	longitudePerturbed := meanLongitude + longPeriodCorrection
	eSinArgPerigee := eccentricity*math.Sin(argPerigee) + longPeriodAy
	eVectorSq := eCosArgPerigee*eCosArgPerigee + eSinArgPerigee*eSinArgPerigee

	if !(eVectorSq < 1.0) {
		return Eci{}, &SatelliteError{Message: "Error: (elsq >= 1.0 or not finite)"}
	}

	keplerMeanAnomaly := math.Mod(longitudePerturbed-raan, TwoPI)
	eccentricAnomaly := keplerMeanAnomaly

	var sinEccAnomaly, cosEccAnomaly, eCosE, eSinE float64
	keplerStepLimit := 1.25 * math.Abs(math.Sqrt(eVectorSq))

	for i := range 10 {
		sinEccAnomaly = math.Sin(eccentricAnomaly)
		cosEccAnomaly = math.Cos(eccentricAnomaly)
		eCosE = eCosArgPerigee*cosEccAnomaly + eSinArgPerigee*sinEccAnomaly
		eSinE = eCosArgPerigee*sinEccAnomaly - eSinArgPerigee*cosEccAnomaly

		keplerResidual := keplerMeanAnomaly - eccentricAnomaly + eSinE
		if math.Abs(keplerResidual) < 1.0e-12 {
			break
		}

		keplerResidualDerivative := 1.0 - eCosE
		eccentricAnomalyCorrection := keplerResidual / keplerResidualDerivative

		if i == 0 {
			if eccentricAnomalyCorrection > keplerStepLimit {
				eccentricAnomalyCorrection = keplerStepLimit
			} else if eccentricAnomalyCorrection < -keplerStepLimit {
				eccentricAnomalyCorrection = -keplerStepLimit
			}
		} else {
			eccentricAnomalyCorrection = keplerResidual / (keplerResidualDerivative + 0.5*eSinE*eccentricAnomalyCorrection)
		}

		eccentricAnomaly += eccentricAnomalyCorrection
	}

	oneMinusEVectorSq := 1.0 - eVectorSq
	semiLatusRectum := semiMajorAxis * oneMinusEVectorSq
	if !(semiLatusRectum >= 0.0) {
		return Eci{}, &SatelliteError{Message: "Error: (pl < 0.0 or not finite)"}
	}

	radius := semiMajorAxis * (1.0 - eCosE)
	oneOverRadius := 1.0 / radius
	radialVelocity := XKE * sqrtSemiMajorAxis * eSinE * oneOverRadius
	transverseVelocity := XKE * math.Sqrt(semiLatusRectum) * oneOverRadius
	smaOverRadius := semiMajorAxis * oneOverRadius
	sqrtOneMinusEVectorSq := math.Sqrt(oneMinusEVectorSq)
	oneOverOnePlusBeta := 1.0 / (1.0 + sqrtOneMinusEVectorSq)
	cosArgLatitude := smaOverRadius * (cosEccAnomaly - eCosArgPerigee + eSinArgPerigee*eSinE*oneOverOnePlusBeta)
	sinArgLatitude := smaOverRadius * (sinEccAnomaly - eSinArgPerigee - eCosArgPerigee*eSinE*oneOverOnePlusBeta)
	sinTwoArgLat := 2.0 * sinArgLatitude * cosArgLatitude
	cosTwoArgLat := 2.0*cosArgLatitude*cosArgLatitude - 1.0

	oneOverSemiLatusRectum := 1.0 / semiLatusRectum
	ck2OverP := CK2 * oneOverSemiLatusRectum
	ck2OverPSq := ck2OverP * oneOverSemiLatusRectum

	radiusPerturbed := radius*(1.0-1.5*ck2OverPSq*sqrtOneMinusEVectorSq*threeCosSqIncMinus1) +
		0.5*ck2OverP*sinSqInc*cosTwoArgLat
	argLatitudePerturbation := -0.25 * ck2OverPSq * sevenCosSqIncMinus1 * sinTwoArgLat
	raanPerturbed := raan + 1.5*ck2OverPSq*cosInclination0*sinTwoArgLat
	inclinationPerturbed := inclination + 1.5*ck2OverPSq*cosInclination0*sinInclination0*cosTwoArgLat
	radialVelocityPerturbed := radialVelocity - meanMotion*ck2OverP*sinSqInc*sinTwoArgLat
	transverseVelocityPerturbed := transverseVelocity + meanMotion*ck2OverP*(sinSqInc*cosTwoArgLat+1.5*threeCosSqIncMinus1)

	sinDelta := math.Sin(argLatitudePerturbation)
	cosDelta := math.Cos(argLatitudePerturbation)
	sinUk := sinArgLatitude*cosDelta + cosArgLatitude*sinDelta
	cosUk := cosArgLatitude*cosDelta - sinArgLatitude*sinDelta
	sinIk := math.Sin(inclinationPerturbed)
	cosIk := math.Cos(inclinationPerturbed)
	sinNodeK := math.Sin(raanPerturbed)
	cosNodeK := math.Cos(raanPerturbed)
	nodeVectorX := -sinNodeK * cosIk
	nodeVectorY := cosNodeK * cosIk
	uBasisX := nodeVectorX*sinUk + cosNodeK*cosUk
	uBasisY := nodeVectorY*sinUk + sinNodeK*cosUk
	uBasisZ := sinIk * sinUk
	vBasisX := nodeVectorX*cosUk - cosNodeK*sinUk
	vBasisY := nodeVectorY*cosUk - sinNodeK*sinUk
	vBasisZ := sinIk * cosUk

	pos := NewVector3(radiusPerturbed*uBasisX*XKMPER, radiusPerturbed*uBasisY*XKMPER, radiusPerturbed*uBasisZ*XKMPER)
	vel := NewVector3(
		(radialVelocityPerturbed*uBasisX+transverseVelocityPerturbed*vBasisX)*XKMPER/60.0,
		(radialVelocityPerturbed*uBasisY+transverseVelocityPerturbed*vBasisY)*XKMPER/60.0,
		(radialVelocityPerturbed*uBasisZ+transverseVelocityPerturbed*vBasisZ)*XKMPER/60.0,
	)

	if !(radiusPerturbed >= 1.0) {
		if !isFinite(radiusPerturbed) {
			return Eci{}, &SatelliteError{Message: "Error: (position radius not finite)"}
		}
		return Eci{}, &DecayedError{Decayed: dt, Position: pos, Velocity: vel}
	}

	return NewEci(dt, pos, vel), nil
}

func evaluateCubicPolynomial(x, c0, c1, c2, c3 float64) float64 {
	return c0 + x*c1 + x*x*c2 + x*x*x*c3
}

func (s *SGP4) deepSpaceInitialise(
	eccentricitySq, sinInclination0, cosInclination0, sqrtOneMinusEccSq, oneMinusEccSq, meanAnomalyDot, argPerigeeDot, raanDot float64,
) {
	const (
		kSolarMeanMotion     = 1.19459e-5
		kSolarC1             = 2.9864797e-6
		kSolarEccentricity   = 0.01675
		kLunarMeanMotion     = 1.5835218e-4
		kLunarC1             = 4.7968065e-7
		kLunarEccentricity   = 0.05490
		kCosSolarInclination = 0.91744867
		kSinSolarInclination = 0.39785416
		kSinSolarArgPerigee  = -0.98088458
		kCosSolarArgPerigee  = 0.1945905
		kSynchronousQ22      = 1.7891679e-6
		kSynchronousQ31      = 2.1460748e-6
		kSynchronousQ33      = 2.2123015e-7
		kResonanceRoot22     = 1.7891679e-6
		kResonanceRoot32     = 3.7393792e-7
		kResonanceRoot44     = 7.3636953e-9
		kResonanceRoot52     = 1.1428639e-7
		kResonanceRoot54     = 2.1765803e-9
	)

	var (
		bodySecularEcc        float64
		bodySecularInc        float64
		bodySecularLong       float64
		bodySecularArgPerigee float64
		bodySecularRaAn       float64
		resonanceFrequency    float64
	)

	inverseSemiMajorAxis0 := 1.0 / s.elements.RecoveredSemiMajorAxis()
	argPerigeeRaAnDot := argPerigeeDot + raanDot
	sinRaAn0 := math.Sin(s.elements.AscendingNode())
	cosRaAn0 := math.Cos(s.elements.AscendingNode())
	sinArgPerigee0 := math.Sin(s.elements.ArgumentPerigee())
	cosArgPerigee0 := math.Cos(s.elements.ArgumentPerigee())

	daysSince1900 := s.elements.Epoch().ToJ1900()

	lunarNodeLongitude := WrapTwoPI(4.5236020 - 9.2422029e-4*daysSince1900)
	sinNodeLon := math.Sin(lunarNodeLongitude)
	cosNodeLon := math.Cos(lunarNodeLongitude)
	cosLunarIncl := 0.91375164 - 0.03568096*cosNodeLon
	sinLunarIncl := math.Sqrt(1.0 - cosLunarIncl*cosLunarIncl)
	sinLunarNodeAngle := 0.089683511 * sinNodeLon / sinLunarIncl
	cosLunarNodeAngle := math.Sqrt(1.0 - sinLunarNodeAngle*sinLunarNodeAngle)
	lunarMeanLongitude := 4.7199672 + 0.22997150*daysSince1900
	lunarPerigeeLongitude := 5.8351514 + 0.0019443680*daysSince1900
	s.deepspaceConsts.lunarMeanAnomaly = WrapTwoPI(lunarMeanLongitude - lunarPerigeeLongitude)
	lunarArgPerigeeSinInterim := 0.39785416 * sinNodeLon / sinLunarIncl
	lunarArgPerigeeCosInterim := cosLunarNodeAngle*cosNodeLon + 0.91744867*sinLunarNodeAngle*sinNodeLon
	lunarArgPerigeeSinInterim = math.Atan2(lunarArgPerigeeSinInterim, lunarArgPerigeeCosInterim)
	lunarArgPerigeeSinInterim = lunarPerigeeLongitude + lunarArgPerigeeSinInterim - lunarNodeLongitude

	cosLunarArgPerigee := math.Cos(lunarArgPerigeeSinInterim)
	sinLunarArgPerigee := math.Sin(lunarArgPerigeeSinInterim)
	s.deepspaceConsts.solarMeanAnomaly = WrapTwoPI(6.2565837 + 0.017201977*daysSince1900)

	cosSolarArgPerigee := kCosSolarArgPerigee
	sinSolarArgPerigee := kSinSolarArgPerigee
	cosSolarIncl := kCosSolarInclination
	sinSolarIncl := kSinSolarInclination
	cosNodeRef := cosRaAn0
	sinNodeRef := sinRaAn0
	bodyC1 := kSolarC1
	bodyMeanMotion := kSolarMeanMotion
	bodyEccentricity := kSolarEccentricity
	inverseMeanMotion := 1.0 / s.elements.RecoveredMeanMotion()

	for cnt := range 2 {
		dirCos1 := cosSolarArgPerigee*cosNodeRef + sinSolarArgPerigee*cosSolarIncl*sinNodeRef
		dirCos3 := -sinSolarArgPerigee*cosNodeRef + cosSolarArgPerigee*cosSolarIncl*sinNodeRef
		dirCos7 := -cosSolarArgPerigee*sinNodeRef + sinSolarArgPerigee*cosSolarIncl*cosNodeRef
		dirCos8 := sinSolarArgPerigee * sinSolarIncl
		dirCos9 := sinSolarArgPerigee*sinNodeRef + cosSolarArgPerigee*cosSolarIncl*cosNodeRef
		dirCos10 := cosSolarArgPerigee * sinSolarIncl
		dirCos2 := cosInclination0*dirCos7 + sinInclination0*dirCos8
		dirCos4 := cosInclination0*dirCos9 + sinInclination0*dirCos10
		dirCos5 := -sinInclination0*dirCos7 + cosInclination0*dirCos8
		dirCos6 := -sinInclination0*dirCos9 + cosInclination0*dirCos10
		rot1 := dirCos1*cosArgPerigee0 + dirCos2*sinArgPerigee0
		rot2 := dirCos3*cosArgPerigee0 + dirCos4*sinArgPerigee0
		rot3 := -dirCos1*sinArgPerigee0 + dirCos2*cosArgPerigee0
		rot4 := -dirCos3*sinArgPerigee0 + dirCos4*cosArgPerigee0
		rot5 := dirCos5 * sinArgPerigee0
		rot6 := dirCos6 * sinArgPerigee0
		rot7 := dirCos5 * cosArgPerigee0
		rot8 := dirCos6 * cosArgPerigee0
		grav31 := 12.0*rot1*rot1 - 3.0*rot3*rot3
		grav32 := 24.0*rot1*rot2 - 6.0*rot3*rot4
		grav33 := 12.0*rot2*rot2 - 3.0*rot4*rot4
		grav1 := 3.0*(dirCos1*dirCos1+dirCos2*dirCos2) + grav31*eccentricitySq
		grav2 := 6.0*(dirCos1*dirCos3+dirCos2*dirCos4) + grav32*eccentricitySq
		grav3 := 3.0*(dirCos3*dirCos3+dirCos4*dirCos4) + grav33*eccentricitySq

		grav11 := -6.0*dirCos1*dirCos5 + eccentricitySq*(-24.0*rot1*rot7-6.0*rot3*rot5)
		grav12 := -6.0*(dirCos1*dirCos6+dirCos3*dirCos5) +
			eccentricitySq*(-24.0*(rot2*rot7+rot1*rot8)-6.0*(rot3*rot6+rot4*rot5))
		grav13 := -6.0*dirCos3*dirCos6 + eccentricitySq*(-24.0*rot2*rot8-6.0*rot4*rot6)
		grav21 := 6.0*dirCos2*dirCos5 + eccentricitySq*(24.0*rot1*rot5-6.0*rot3*rot7)
		grav22 := 6.0*(dirCos4*dirCos5+dirCos2*dirCos6) +
			eccentricitySq*(24.0*(rot2*rot5+rot1*rot6)-6.0*(rot4*rot7+rot3*rot8))
		grav23 := 6.0*dirCos4*dirCos6 + eccentricitySq*(24.0*rot2*rot6-6.0*rot4*rot8)

		grav1 = grav1 + grav1 + oneMinusEccSq*grav31
		grav2 = grav2 + grav2 + oneMinusEccSq*grav32
		grav3 = grav3 + grav3 + oneMinusEccSq*grav33

		dot3 := bodyC1 * inverseMeanMotion
		dot2 := -0.5 * dot3 / sqrtOneMinusEccSq
		dot4 := dot3 * sqrtOneMinusEccSq
		dot1 := -15.0 * s.elements.Eccentricity() * dot4
		dot5 := rot1*rot3 + rot2*rot4
		dot6 := rot2*rot3 + rot1*rot4
		dot7 := rot2*rot4 - rot1*rot3

		bodySecularEcc = dot1 * bodyMeanMotion * dot5
		bodySecularInc = dot2 * bodyMeanMotion * (grav11 + grav13)
		bodySecularLong = -bodyMeanMotion * dot3 * (grav1 + grav3 - 14.0 - 6.0*eccentricitySq)
		bodySecularArgPerigee = dot4 * bodyMeanMotion * (grav31 + grav33 - 6.0)

		if s.elements.Inclination() < 5.2359877e-2 || s.elements.Inclination() > PI-5.2359877e-2 {
			bodySecularRaAn = 0.0
		} else {
			bodySecularRaAn = (-bodyMeanMotion * dot2 * (grav21 + grav23)) / sinInclination0
		}

		s.deepspaceConsts.lunarEcc2 = 2.0 * dot1 * dot6
		s.deepspaceConsts.lunarEcc3 = 2.0 * dot1 * dot7
		s.deepspaceConsts.lunarInc2 = 2.0 * dot2 * grav12
		s.deepspaceConsts.lunarInc3 = 2.0 * dot2 * (grav13 - grav11)
		s.deepspaceConsts.lunarLong2 = -2.0 * dot3 * grav2
		s.deepspaceConsts.lunarLong3 = -2.0 * dot3 * (grav3 - grav1)
		s.deepspaceConsts.lunarLong4 = -2.0 * dot3 * (-21.0 - 9.0*eccentricitySq) * bodyEccentricity
		s.deepspaceConsts.lunarArgPerigee2 = 2.0 * dot4 * grav32
		s.deepspaceConsts.lunarArgPerigee3 = 2.0 * dot4 * (grav33 - grav31)
		s.deepspaceConsts.lunarArgPerigee4 = -18.0 * dot4 * bodyEccentricity
		s.deepspaceConsts.lunarRaAn2 = -2.0 * dot2 * grav22
		s.deepspaceConsts.lunarRaAn3 = -2.0 * dot2 * (grav23 - grav21)

		if cnt == 1 {
			break
		}

		s.deepspaceConsts.totalSecularEcc = bodySecularEcc
		s.deepspaceConsts.totalSecularInc = bodySecularInc
		s.deepspaceConsts.totalSecularLong = bodySecularLong
		s.deepspaceConsts.totalSecularRaAn = bodySecularRaAn
		s.deepspaceConsts.totalSecularArgPerigee = bodySecularArgPerigee - cosInclination0*s.deepspaceConsts.totalSecularRaAn
		s.deepspaceConsts.solarEcc2 = s.deepspaceConsts.lunarEcc2
		s.deepspaceConsts.solarInc2 = s.deepspaceConsts.lunarInc2
		s.deepspaceConsts.solarLong2 = s.deepspaceConsts.lunarLong2
		s.deepspaceConsts.solarArgPerigee2 = s.deepspaceConsts.lunarArgPerigee2
		s.deepspaceConsts.solarRaAn2 = s.deepspaceConsts.lunarRaAn2
		s.deepspaceConsts.solarEcc3 = s.deepspaceConsts.lunarEcc3
		s.deepspaceConsts.solarInc3 = s.deepspaceConsts.lunarInc3
		s.deepspaceConsts.solarLong3 = s.deepspaceConsts.lunarLong3
		s.deepspaceConsts.solarArgPerigee3 = s.deepspaceConsts.lunarArgPerigee3
		s.deepspaceConsts.solarRaAn3 = s.deepspaceConsts.lunarRaAn3
		s.deepspaceConsts.solarLong4 = s.deepspaceConsts.lunarLong4
		s.deepspaceConsts.solarArgPerigee4 = s.deepspaceConsts.lunarArgPerigee4

		cosSolarArgPerigee = cosLunarArgPerigee
		sinSolarArgPerigee = sinLunarArgPerigee
		cosSolarIncl = cosLunarIncl
		sinSolarIncl = sinLunarIncl
		cosNodeRef = cosLunarNodeAngle*cosRaAn0 + sinLunarNodeAngle*sinRaAn0
		sinNodeRef = sinRaAn0*cosLunarNodeAngle - cosRaAn0*sinLunarNodeAngle
		bodyMeanMotion = kLunarMeanMotion
		bodyC1 = kLunarC1
		bodyEccentricity = kLunarEccentricity
	}

	s.deepspaceConsts.totalSecularEcc += bodySecularEcc
	s.deepspaceConsts.totalSecularInc += bodySecularInc
	s.deepspaceConsts.totalSecularLong += bodySecularLong
	s.deepspaceConsts.totalSecularArgPerigee += bodySecularArgPerigee - cosInclination0*bodySecularRaAn
	s.deepspaceConsts.totalSecularRaAn += bodySecularRaAn

	s.deepspaceConsts.shape = orbitShapeNone

	if s.elements.RecoveredMeanMotion() < 0.0052359877 && s.elements.RecoveredMeanMotion() > 0.0034906585 {
		s.deepspaceConsts.shape = orbitShapeSynchronous

		resonanceG200 := 1.0 + eccentricitySq*(-2.5+0.8125*eccentricitySq)
		resonanceG310 := 1.0 + 2.0*eccentricitySq
		resonanceG300 := 1.0 + eccentricitySq*(-6.0+6.60937*eccentricitySq)
		resonanceF220 := 0.75 * (1.0 + cosInclination0) * (1.0 + cosInclination0)
		resonanceF311 := 0.9375*sinInclination0*sinInclination0*(1.0+3.0*cosInclination0) - 0.75*(1.0+cosInclination0)
		resonanceF330 := 1.0 + cosInclination0
		resonanceF330 = 1.875 * resonanceF330 * resonanceF330 * resonanceF330

		s.deepspaceConsts.synchronousDel1 = 3.0 * s.elements.RecoveredMeanMotion() * s.elements.RecoveredMeanMotion() *
			inverseSemiMajorAxis0 * inverseSemiMajorAxis0
		s.deepspaceConsts.synchronousDel2 = 2.0 * s.deepspaceConsts.synchronousDel1 * resonanceF220 * resonanceG200 * kSynchronousQ22
		s.deepspaceConsts.synchronousDel3 = 3.0 * s.deepspaceConsts.synchronousDel1 * resonanceF330 * resonanceG300 *
			kSynchronousQ33 * inverseSemiMajorAxis0
		s.deepspaceConsts.synchronousDel1 = s.deepspaceConsts.synchronousDel1 * resonanceF311 * resonanceG310 *
			kSynchronousQ31 * inverseSemiMajorAxis0

		s.deepspaceConsts.resonancePhase0 = WrapTwoPI(
			s.elements.MeanAnomaly() + s.elements.AscendingNode() + s.elements.ArgumentPerigee() -
				s.deepspaceConsts.greenwichSiderealTime,
		)
		resonanceFrequency = meanAnomalyDot + argPerigeeRaAnDot - THDT + s.deepspaceConsts.totalSecularLong +
			s.deepspaceConsts.totalSecularArgPerigee + s.deepspaceConsts.totalSecularRaAn
	} else if s.elements.RecoveredMeanMotion() >= 8.26e-3 && s.elements.RecoveredMeanMotion() <= 9.24e-3 &&
		s.elements.Eccentricity() >= 0.5 {
		s.deepspaceConsts.shape = orbitShapeResonance

		var resonanceG211, resonanceG310, resonanceG322, resonanceG410, resonanceG422, resonanceG520 float64
		resonanceG201 := -0.306 - (s.elements.Eccentricity()-0.64)*0.440

		ecc := s.elements.Eccentricity()
		if ecc <= 0.65 {
			resonanceG211 = evaluateCubicPolynomial(ecc, 3.616, -13.247, 16.290, 0.0)
			resonanceG310 = evaluateCubicPolynomial(ecc, -19.302, 117.390, -228.419, 156.591)
			resonanceG322 = evaluateCubicPolynomial(ecc, -18.9068, 109.7927, -214.6334, 146.5816)
			resonanceG410 = evaluateCubicPolynomial(ecc, -41.122, 242.694, -471.094, 313.953)
			resonanceG422 = evaluateCubicPolynomial(ecc, -146.407, 841.880, -1629.014, 1083.435)
			resonanceG520 = evaluateCubicPolynomial(ecc, -532.114, 3017.977, -5740.032, 3708.276)
		} else {
			resonanceG211 = evaluateCubicPolynomial(ecc, -72.099, 331.819, -508.738, 266.724)
			resonanceG310 = evaluateCubicPolynomial(ecc, -346.844, 1582.851, -2415.925, 1246.113)
			resonanceG322 = evaluateCubicPolynomial(ecc, -342.585, 1554.908, -2366.899, 1215.972)
			resonanceG410 = evaluateCubicPolynomial(ecc, -1052.797, 4758.686, -7193.992, 3651.957)
			resonanceG422 = evaluateCubicPolynomial(ecc, -3581.69, 16178.11, -24462.77, 12422.52)

			if ecc <= 0.715 {
				resonanceG520 = evaluateCubicPolynomial(ecc, 1464.74, -4664.75, 3763.64, 0.0)
			} else {
				resonanceG520 = evaluateCubicPolynomial(ecc, -5149.66, 29936.92, -54087.36, 31324.56)
			}
		}

		var resonanceG533, resonanceG521, resonanceG532 float64
		if ecc < 0.7 {
			resonanceG533 = evaluateCubicPolynomial(ecc, -919.2277, 4988.61, -9064.77, 5542.21)
			resonanceG521 = evaluateCubicPolynomial(ecc, -822.71072, 4568.6173, -8491.4146, 5337.524)
			resonanceG532 = evaluateCubicPolynomial(ecc, -853.666, 4690.25, -8624.77, 5341.4)
		} else {
			resonanceG533 = evaluateCubicPolynomial(ecc, -37995.78, 161616.52, -229838.2, 109377.94)
			resonanceG521 = evaluateCubicPolynomial(ecc, -51752.104, 218913.95, -309468.16, 146349.42)
			resonanceG532 = evaluateCubicPolynomial(ecc, -40023.88, 170470.89, -242699.48, 115605.82)
		}

		sinSqInc := sinInclination0 * sinInclination0
		cosSqInc := cosInclination0 * cosInclination0
		resonanceF220 := 0.75 * (1.0 + 2.0*cosInclination0 + cosSqInc)
		f221 := 1.5 * sinSqInc
		f321 := 1.875 * sinInclination0 * (1.0 - 2.0*cosInclination0 - 3.0*cosSqInc)
		f322 := -1.875 * sinInclination0 * (1.0 + 2.0*cosInclination0 - 3.0*cosSqInc)
		f441 := 35.0 * sinSqInc * resonanceF220
		f442 := 39.3750 * sinSqInc * sinSqInc
		f522 := 9.84375 * sinInclination0 *
			(sinSqInc*(1.0-2.0*cosInclination0-5.0*cosSqInc) +
				0.33333333*(-2.0+4.0*cosInclination0+6.0*cosSqInc))
		f523 := sinInclination0 * (4.92187512*sinSqInc*(-2.0-4.0*cosInclination0+10.0*cosSqInc) +
			6.56250012*(1.0+2.0*cosInclination0-3.0*cosSqInc))
		f542 := 29.53125 * sinInclination0 *
			(2.0 - 8.0*cosInclination0 + cosSqInc*(-12.0+8.0*cosInclination0+10.0*cosSqInc))
		f543 := 29.53125 * sinInclination0 *
			(-2.0 - 8.0*cosInclination0 + cosSqInc*(12.0+8.0*cosInclination0-10.0*cosSqInc))

		meanMotionSq := s.elements.RecoveredMeanMotion() * s.elements.RecoveredMeanMotion()
		inverseSmaSq := inverseSemiMajorAxis0 * inverseSemiMajorAxis0

		resonancePrefactor := 3.0 * meanMotionSq * inverseSmaSq
		resonanceCoef := resonancePrefactor * kResonanceRoot22
		s.deepspaceConsts.resonanceD2201 = resonanceCoef * resonanceF220 * resonanceG201
		s.deepspaceConsts.resonanceD2211 = resonanceCoef * f221 * resonanceG211

		resonancePrefactor *= inverseSemiMajorAxis0
		resonanceCoef = resonancePrefactor * kResonanceRoot32
		s.deepspaceConsts.resonanceD3210 = resonanceCoef * f321 * resonanceG310
		s.deepspaceConsts.resonanceD3222 = resonanceCoef * f322 * resonanceG322

		resonancePrefactor *= inverseSemiMajorAxis0
		resonanceCoef = 2.0 * resonancePrefactor * kResonanceRoot44
		s.deepspaceConsts.resonanceD4410 = resonanceCoef * f441 * resonanceG410
		s.deepspaceConsts.resonanceD4422 = resonanceCoef * f442 * resonanceG422

		resonancePrefactor *= inverseSemiMajorAxis0
		resonanceCoef = resonancePrefactor * kResonanceRoot52
		s.deepspaceConsts.resonanceD5220 = resonanceCoef * f522 * resonanceG520
		s.deepspaceConsts.resonanceD5232 = resonanceCoef * f523 * resonanceG532

		resonanceCoef = 2.0 * resonancePrefactor * kResonanceRoot54
		s.deepspaceConsts.resonanceD5421 = resonanceCoef * f542 * resonanceG521
		s.deepspaceConsts.resonanceD5433 = resonanceCoef * f543 * resonanceG533

		s.deepspaceConsts.resonancePhase0 = WrapTwoPI(
			s.elements.MeanAnomaly() + s.elements.AscendingNode() + s.elements.AscendingNode() -
				s.deepspaceConsts.greenwichSiderealTime - s.deepspaceConsts.greenwichSiderealTime,
		)
		resonanceFrequency = meanAnomalyDot + raanDot + raanDot - THDT - THDT +
			s.deepspaceConsts.totalSecularLong + s.deepspaceConsts.totalSecularRaAn + s.deepspaceConsts.totalSecularRaAn
	}

	if s.deepspaceConsts.shape != orbitShapeNone {
		s.deepspaceConsts.resonancePhaseRate = resonanceFrequency - s.elements.RecoveredMeanMotion()
		s.integrator.integratorTime = 0.0
		s.integrator.resonanceMeanMotion = s.elements.RecoveredMeanMotion()
		s.integrator.resonancePhase = s.deepspaceConsts.resonancePhase0
	}
}

func deepSpacePeriodics(
	tsince float64,
	ds deepSpaceConstants,
	eccentricity, inclination, argPerigee, raan, meanAnomaly *float64,
) {
	const (
		kSolarEccentricity = 0.01675
		kSolarMeanMotion   = 1.19459e-5
		kLunarMeanMotion   = 1.5835218e-4
		kLunarEccentricity = 0.05490
	)

	bodyMeanAnomaly := WrapTwoPI(ds.solarMeanAnomaly + kSolarMeanMotion*tsince)
	bodyEccAnomaly := bodyMeanAnomaly + 2.0*kSolarEccentricity*math.Sin(bodyMeanAnomaly)
	sinEccAnomaly := math.Sin(bodyEccAnomaly)
	fourier2 := 0.5*sinEccAnomaly*sinEccAnomaly - 0.25
	fourier3 := -0.5 * sinEccAnomaly * math.Cos(bodyEccAnomaly)

	solarPerturbEcc := ds.solarEcc2*fourier2 + ds.solarEcc3*fourier3
	solarPerturbInc := ds.solarInc2*fourier2 + ds.solarInc3*fourier3
	solarPerturbLong := ds.solarLong2*fourier2 + ds.solarLong3*fourier3 + ds.solarLong4*sinEccAnomaly
	solarPerturbArgPerigee := ds.solarArgPerigee2*fourier2 + ds.solarArgPerigee3*fourier3 + ds.solarArgPerigee4*sinEccAnomaly
	solarPerturbRaAn := ds.solarRaAn2*fourier2 + ds.solarRaAn3*fourier3

	bodyMeanAnomaly = WrapTwoPI(ds.lunarMeanAnomaly + kLunarMeanMotion*tsince)
	bodyEccAnomaly = bodyMeanAnomaly + 2.0*kLunarEccentricity*math.Sin(bodyMeanAnomaly)
	sinEccAnomaly = math.Sin(bodyEccAnomaly)
	fourier2 = 0.5*sinEccAnomaly*sinEccAnomaly - 0.25
	fourier3 = -0.5 * sinEccAnomaly * math.Cos(bodyEccAnomaly)

	lunarPerturbEcc := ds.lunarEcc2*fourier2 + ds.lunarEcc3*fourier3
	lunarPerturbInc := ds.lunarInc2*fourier2 + ds.lunarInc3*fourier3
	lunarPerturbLong := ds.lunarLong2*fourier2 + ds.lunarLong3*fourier3 + ds.lunarLong4*sinEccAnomaly
	lunarPerturbArgPerigee := ds.lunarArgPerigee2*fourier2 + ds.lunarArgPerigee3*fourier3 + ds.lunarArgPerigee4*sinEccAnomaly
	lunarPerturbRaAn := ds.lunarRaAn2*fourier2 + ds.lunarRaAn3*fourier3

	perturbEcc := solarPerturbEcc + lunarPerturbEcc
	perturbInc := solarPerturbInc + lunarPerturbInc
	perturbLong := solarPerturbLong + lunarPerturbLong
	perturbArgPerigee := solarPerturbArgPerigee + lunarPerturbArgPerigee
	perturbRaAn := solarPerturbRaAn + lunarPerturbRaAn

	*inclination += perturbInc
	*eccentricity += perturbEcc

	sinIncl := math.Sin(*inclination)
	cosIncl := math.Cos(*inclination)

	if *inclination >= 0.2 {
		*argPerigee += perturbArgPerigee - cosIncl*perturbRaAn/sinIncl
		*raan += perturbRaAn / sinIncl
		*meanAnomaly += perturbLong
	} else {
		sinRaAn := math.Sin(*raan)
		cosRaAn := math.Cos(*raan)
		lyddaneAlpha := sinIncl * sinRaAn
		lyddaneBeta := sinIncl * cosRaAn
		dAlphaLyddane := perturbRaAn*cosRaAn + perturbInc*cosIncl*sinRaAn
		dBetaLyddane := -perturbRaAn*sinRaAn + perturbInc*cosIncl*cosRaAn
		lyddaneAlpha += dAlphaLyddane
		lyddaneBeta += dBetaLyddane
		*raan = WrapTwoPI(*raan)
		perturbedLongitude := *meanAnomaly + *argPerigee + cosIncl*(*raan)
		longitudePerturb := perturbLong + perturbArgPerigee - perturbInc*(*raan)*sinIncl
		perturbedLongitude += longitudePerturb
		previousRaAn := *raan
		*raan = math.Atan2(lyddaneAlpha, lyddaneBeta)

		if math.Abs(previousRaAn-*raan) > PI {
			if *raan < previousRaAn {
				*raan += TwoPI
			} else {
				*raan -= TwoPI
			}
		}

		*meanAnomaly += perturbLong
		*argPerigee = perturbedLongitude - *meanAnomaly - cosIncl*(*raan)
	}
}

func deepSpaceSecular(
	tsince float64,
	elements OrbitalElements,
	common commonConstants,
	ds deepSpaceConstants,
	integ *integratorParams,
	meanAnomaly, argPerigee, raan, eccentricity, inclination, meanMotion *float64,
) {
	const (
		kResonanceG22          = 5.7686396
		kResonanceG32          = 0.95240898
		kResonanceG44          = 1.8014998
		kResonanceG52          = 1.0508330
		kResonanceG54          = 4.4108898
		kResonanceFasx2        = 0.13130908
		kResonanceFasx4        = 2.8843198
		kResonanceFasx6        = 0.37448087
		kIntegratorStep        = 720.0
		kIntegratorStepSquared = 259200.0
	)

	*meanAnomaly += ds.totalSecularLong * tsince
	*argPerigee += ds.totalSecularArgPerigee * tsince
	*raan += ds.totalSecularRaAn * tsince
	*eccentricity += ds.totalSecularEcc * tsince
	*inclination += ds.totalSecularInc * tsince

	if ds.shape == orbitShapeNone {
		return
	}

	if math.Abs(tsince) < kIntegratorStep || tsince*integ.integratorTime <= 0.0 ||
		math.Abs(tsince) < math.Abs(integ.integratorTime) {
		integ.integratorTime = 0.0
		integ.resonanceMeanMotion = elements.RecoveredMeanMotion()
		integ.resonancePhase = ds.resonancePhase0
	}

	for {
		var meanMotionDot, meanMotionSecondDerivative float64
		if ds.shape == orbitShapeSynchronous {
			meanMotionDot = ds.synchronousDel1*math.Sin(integ.resonancePhase-kResonanceFasx2) +
				ds.synchronousDel2*math.Sin(2.0*(integ.resonancePhase-kResonanceFasx4)) +
				ds.synchronousDel3*math.Sin(3.0*(integ.resonancePhase-kResonanceFasx6))
			meanMotionSecondDerivative = ds.synchronousDel1*math.Cos(integ.resonancePhase-kResonanceFasx2) +
				2.0*ds.synchronousDel2*math.Cos(2.0*(integ.resonancePhase-kResonanceFasx4)) +
				3.0*ds.synchronousDel3*math.Cos(3.0*(integ.resonancePhase-kResonanceFasx6))
		} else {
			argPerigeeAtTime := elements.ArgumentPerigee() + common.argPerigeeDot*integ.integratorTime
			twoArgPerigeeAtTime := argPerigeeAtTime + argPerigeeAtTime
			twoResonancePhase := integ.resonancePhase + integ.resonancePhase

			meanMotionDot = ds.resonanceD2201*math.Sin(twoArgPerigeeAtTime+integ.resonancePhase-kResonanceG22) +
				ds.resonanceD2211*math.Sin(integ.resonancePhase-kResonanceG22) +
				ds.resonanceD3210*math.Sin(argPerigeeAtTime+integ.resonancePhase-kResonanceG32) +
				ds.resonanceD3222*math.Sin(-argPerigeeAtTime+integ.resonancePhase-kResonanceG32) +
				ds.resonanceD4410*math.Sin(twoArgPerigeeAtTime+twoResonancePhase-kResonanceG44) +
				ds.resonanceD4422*math.Sin(twoResonancePhase-kResonanceG44) +
				ds.resonanceD5220*math.Sin(argPerigeeAtTime+integ.resonancePhase-kResonanceG52) +
				ds.resonanceD5232*math.Sin(-argPerigeeAtTime+integ.resonancePhase-kResonanceG52) +
				ds.resonanceD5421*math.Sin(argPerigeeAtTime+twoResonancePhase-kResonanceG54) +
				ds.resonanceD5433*math.Sin(-argPerigeeAtTime+twoResonancePhase-kResonanceG54)

			meanMotionSecondDerivative = ds.resonanceD2201*math.Cos(twoArgPerigeeAtTime+integ.resonancePhase-kResonanceG22) +
				ds.resonanceD2211*math.Cos(integ.resonancePhase-kResonanceG22) +
				ds.resonanceD3210*math.Cos(argPerigeeAtTime+integ.resonancePhase-kResonanceG32) +
				ds.resonanceD3222*math.Cos(-argPerigeeAtTime+integ.resonancePhase-kResonanceG32) +
				ds.resonanceD5220*math.Cos(argPerigeeAtTime+integ.resonancePhase-kResonanceG52) +
				ds.resonanceD5232*math.Cos(-argPerigeeAtTime+integ.resonancePhase-kResonanceG52) +
				2.0*(ds.resonanceD4410*math.Cos(twoArgPerigeeAtTime+twoResonancePhase-kResonanceG44)+
					ds.resonanceD4422*math.Cos(twoResonancePhase-kResonanceG44)+
					ds.resonanceD5421*math.Cos(argPerigeeAtTime+twoResonancePhase-kResonanceG54)+
					ds.resonanceD5433*math.Cos(-argPerigeeAtTime+twoResonancePhase-kResonanceG54))
		}

		resonancePhaseDot := integ.resonanceMeanMotion + ds.resonancePhaseRate
		meanMotionSecondDerivative *= resonancePhaseDot

		timeRemaining := tsince - integ.integratorTime
		if math.Abs(timeRemaining) >= kIntegratorStep {
			integrationStep := kIntegratorStep
			if timeRemaining < 0.0 {
				integrationStep = -kIntegratorStep
			}
			integ.resonancePhase += resonancePhaseDot*integrationStep + meanMotionDot*kIntegratorStepSquared
			integ.resonanceMeanMotion += meanMotionDot*integrationStep + meanMotionSecondDerivative*kIntegratorStepSquared
			integ.integratorTime += integrationStep
		} else {
			*meanMotion = integ.resonanceMeanMotion + meanMotionDot*timeRemaining +
				meanMotionSecondDerivative*timeRemaining*timeRemaining*0.5
			resonancePhaseAtTime := integ.resonancePhase + resonancePhaseDot*timeRemaining +
				meanMotionDot*timeRemaining*timeRemaining*0.5

			greenwichSiderealTime := WrapTwoPI(ds.greenwichSiderealTime + tsince*THDT)
			if ds.shape == orbitShapeSynchronous {
				*meanAnomaly = resonancePhaseAtTime + greenwichSiderealTime - *raan - *argPerigee
			} else {
				*meanAnomaly = resonancePhaseAtTime + 2.0*(greenwichSiderealTime-*raan)
			}
			return
		}
	}
}
