package sgp4

import (
	"fmt"
	"math"
	"time"
)

var (
	daysInMonth = [2][13]int{
		{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31},
		{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31},
	}
	cumulDaysInMonth = [2][13]int{
		{0, 0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334},
		{0, 0, 31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335},
	}
)

// DateTime represents a UTC instant in time with microsecond precision (0001-01-01 onward).
// Its zero value represents 0001-01-01 00:00:00.000000 UTC.
type DateTime struct {
	ticks int64
}

// NewDateTimeFromTicks constructs a DateTime from raw microsecond ticks since 0001-01-01 00:00:00 UTC.
func NewDateTimeFromTicks(ticks int64) DateTime {
	return DateTime{ticks: ticks}
}

// NewDateTimeFromDOY constructs a DateTime from a year and 1-based fractional day-of-year.
func NewDateTimeFromDOY(year int, doy float64) (DateTime, error) {
	if !IsValidYear(year) {
		return DateTime{}, fmt.Errorf("invalid year %d", year)
	}
	absDays := absoluteDaysDOY(year, doy)
	return DateTime{ticks: int64(absDays * float64(TicksPerDay))}, nil
}

// NewDateTimeYMD constructs a DateTime at 00:00:00.000000 UTC on the given date.
func NewDateTimeYMD(year, month, day int) (DateTime, error) {
	return NewDateTime(year, month, day, 0, 0, 0, 0)
}

// NewDateTimeHMS constructs a DateTime with microsecond 0.
func NewDateTimeHMS(year, month, day, hour, minute, second int) (DateTime, error) {
	return NewDateTime(year, month, day, hour, minute, second, 0)
}

// NewDateTime constructs a DateTime after validating all calendar and clock fields.
func NewDateTime(year, month, day, hour, minute, second, microsecond int) (DateTime, error) {
	if !IsValidYearMonthDay(year, month, day) ||
		hour < 0 || hour > 23 ||
		minute < 0 || minute > 59 ||
		second < 0 || second > 59 ||
		microsecond < 0 || microsecond > 999999 {
		return DateTime{}, fmt.Errorf("invalid date/time: %04d-%02d-%02d %02d:%02d:%02d.%06d",
			year, month, day, hour, minute, second, microsecond)
	}
	absDays := absoluteDaysYMD(year, month, day)
	return DateTime{ticks: NewTimeSpan(absDays, hour, minute, second, microsecond).Ticks()}, nil
}

// DateTimeNow returns the current UTC time as a DateTime.
func DateTimeNow(useMicroseconds bool) DateTime {
	now := time.Now().UTC()
	if useMicroseconds {
		return DateTime{ticks: UnixEpochTicks + now.UnixMicro()}
	}
	return DateTime{ticks: UnixEpochTicks + now.Unix()*TicksPerSecond}
}

// DateTimeFromTime converts a Go time.Time (in UTC) to a DateTime.
func DateTimeFromTime(t time.Time) (DateTime, error) {
	u := t.UTC()
	return NewDateTime(u.Year(), int(u.Month()), u.Day(), u.Hour(), u.Minute(), u.Second(), u.Nanosecond()/1000)
}

// ToTime converts the DateTime to a UTC time.Time.
func (dt DateTime) ToTime() time.Time {
	y, m, d := dt.Date()
	return time.Date(y, time.Month(m), d, dt.Hour(), dt.Minute(), dt.Second(), dt.Microsecond()*1000, time.UTC)
}

// IsLeapYear reports whether year is a Gregorian leap year (valid for years 1..9999).
func IsLeapYear(year int) bool {
	if !IsValidYear(year) {
		return false
	}
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

// IsValidYear reports whether year is within [1, 9999].
func IsValidYear(year int) bool {
	return year >= 1 && year <= 9999
}

// IsValidYearMonth reports whether year is valid and month is within [1, 12].
func IsValidYearMonth(year, month int) bool {
	return IsValidYear(year) && month >= 1 && month <= 12
}

// IsValidYearMonthDay reports whether (year, month, day) is a valid Gregorian date.
func IsValidYearMonthDay(year, month, day int) bool {
	if !IsValidYearMonth(year, month) {
		return false
	}
	return day >= 1 && day <= DaysInMonth(year, month)
}

// DaysInMonth returns the number of days in (year, month), or 0 if invalid.
func DaysInMonth(year, month int) int {
	if !IsValidYearMonth(year, month) {
		return 0
	}
	if IsLeapYear(year) {
		return daysInMonth[1][month]
	}
	return daysInMonth[0][month]
}

// DayOfYear returns the 1-based day of the year for (year, month, day).
func DayOfYear(year, month, day int) int {
	if !IsValidYearMonthDay(year, month, day) {
		return 0
	}
	if IsLeapYear(year) {
		return day + cumulDaysInMonth[1][month]
	}
	return day + cumulDaysInMonth[0][month]
}

func absoluteDaysDOY(year int, doy float64) float64 {
	prevYear := int64(year - 1)
	daysSoFar := 365*prevYear + prevYear/4 - prevYear/100 + prevYear/400
	return float64(daysSoFar) + doy - 1.0
}

func absoluteDaysYMD(year, month, day int) int {
	prevYear := year - 1
	return DayOfYear(year, month, day) - 1 + 365*prevYear + prevYear/4 - prevYear/100 + prevYear/400
}

// Ticks returns the raw microsecond tick count.
func (dt DateTime) Ticks() int64 {
	return dt.ticks
}

// TimeOfDay returns the elapsed time since midnight as a TimeSpan.
func (dt DateTime) TimeOfDay() TimeSpan {
	return TimeSpan{ticks: dt.ticks % TicksPerDay}
}

// DayOfWeek returns the day of the week (0 = Sunday .. 6 = Saturday).
func (dt DateTime) DayOfWeek() int {
	return int(((dt.ticks / TicksPerDay) + 1) % 7)
}

// Equals reports whether dt and other represent the same instant.
func (dt DateTime) Equals(other DateTime) bool {
	return dt.ticks == other.ticks
}

// Compare returns -1 if dt < other, 0 if dt == other, and 1 if dt > other.
func (dt DateTime) Compare(other DateTime) int {
	if dt.ticks < other.ticks {
		return -1
	}
	if dt.ticks > other.ticks {
		return 1
	}
	return 0
}

// AddYears returns dt advanced by years calendar years (clamping Feb 29 to Feb 28 in non-leap years).
func (dt DateTime) AddYears(years int) DateTime {
	return dt.AddMonths(years * 12)
}

// AddMonths returns dt advanced by months calendar months (clamping day to month length).
func (dt DateTime) AddMonths(months int) DateTime {
	year, month, day := dt.Date()
	month += months % 12
	year += months / 12

	if month < 1 {
		month += 12
		year--
	} else if month > 12 {
		month -= 12
		year++
	}

	maxDay := DaysInMonth(year, month)
	if day > maxDay {
		day = maxDay
	}

	base, _ := NewDateTimeYMD(year, month, day)
	return base.Add(dt.TimeOfDay())
}

// Add returns dt + ts.
func (dt DateTime) Add(ts TimeSpan) DateTime {
	return dt.AddTicks(ts.Ticks())
}

// SubTimeSpan returns dt - ts.
func (dt DateTime) SubTimeSpan(ts TimeSpan) DateTime {
	return DateTime{ticks: dt.ticks - ts.Ticks()}
}

// Sub returns the TimeSpan difference dt - other.
func (dt DateTime) Sub(other DateTime) TimeSpan {
	return TimeSpan{ticks: dt.ticks - other.ticks}
}

// AddDays returns dt shifted by fractional days.
func (dt DateTime) AddDays(days float64) DateTime {
	return dt.AddMicroseconds(days * 86400000000.0)
}

// AddHours returns dt shifted by fractional hours.
func (dt DateTime) AddHours(hours float64) DateTime {
	return dt.AddMicroseconds(hours * 3600000000.0)
}

// AddMinutes returns dt shifted by fractional minutes.
func (dt DateTime) AddMinutes(minutes float64) DateTime {
	return dt.AddMicroseconds(minutes * 60000000.0)
}

// AddSeconds returns dt shifted by fractional seconds.
func (dt DateTime) AddSeconds(seconds float64) DateTime {
	return dt.AddMicroseconds(seconds * 1000000.0)
}

// AddMicroseconds returns dt shifted by microseconds.
func (dt DateTime) AddMicroseconds(microseconds float64) DateTime {
	ticks := int64(microseconds * float64(TicksPerMicrosecond))
	return dt.AddTicks(ticks)
}

// AddTicks returns dt shifted by ticks microseconds.
func (dt DateTime) AddTicks(ticks int64) DateTime {
	return DateTime{ticks: dt.ticks + ticks}
}

// Date returns the (year, month, day) components of dt.
func (dt DateTime) Date() (year, month, day int) {
	totalDays := int(dt.ticks / TicksPerDay)

	num400 := totalDays / 146097
	totalDays -= num400 * 146097

	num100 := totalDays / 36524
	if num100 == 4 {
		num100 = 3
	}
	totalDays -= num100 * 36524

	num4 := totalDays / 1461
	totalDays -= num4 * 1461

	num1 := totalDays / 365
	if num1 == 4 {
		num1 = 3
	}
	totalDays -= num1 * 365

	year = num400*400 + num100*100 + num4*4 + num1 + 1

	var dim *[13]int
	if IsLeapYear(year) {
		dim = &daysInMonth[1]
	} else {
		dim = &daysInMonth[0]
	}

	month = 1
	for month <= 12 && totalDays >= dim[month] {
		totalDays -= dim[month]
		month++
	}
	day = totalDays + 1
	return year, month, day
}

// Year returns the year component.
func (dt DateTime) Year() int {
	y, _, _ := dt.Date()
	return y
}

// Month returns the month component (1..12).
func (dt DateTime) Month() int {
	_, m, _ := dt.Date()
	return m
}

// Day returns the day of month component (1..31).
func (dt DateTime) Day() int {
	_, _, d := dt.Date()
	return d
}

// Hour returns the hour component (0..23).
func (dt DateTime) Hour() int {
	return int(dt.ticks % TicksPerDay / TicksPerHour)
}

// Minute returns the minute component (0..59).
func (dt DateTime) Minute() int {
	return int(dt.ticks % TicksPerHour / TicksPerMinute)
}

// Second returns the second component (0..59).
func (dt DateTime) Second() int {
	return int(dt.ticks % TicksPerMinute / TicksPerSecond)
}

// Microsecond returns the microsecond component (0..999999).
func (dt DateTime) Microsecond() int {
	return int(dt.ticks % TicksPerSecond / TicksPerMicrosecond)
}

// ToJulian converts dt to a Julian Date.
func (dt DateTime) ToJulian() float64 {
	return TimeSpan{ticks: dt.ticks}.TotalDays() + 1721425.5
}

// ToGreenwichSiderealTime returns Greenwich Mean Sidereal Time in radians [0, 2*pi).
func (dt DateTime) ToGreenwichSiderealTime() float64 {
	jd := dt.ToJulian()
	jd0 := math.Floor(jd+0.5) - 0.5
	t := (jd0 - 2451545.0) / 36525.0
	jdf := jd - jd0

	gt := 24110.54841 + t*(8640184.812866+t*(0.093104-t*6.2e-6))
	gt += jdf * 1.00273790935 * 86400.0

	return WrapTwoPI(DegreesToRadians(gt / 240.0))
}

// ToJ1900 returns the modified Julian Date since J1900.0 (1900-01-01 12:00 TT).
func (dt DateTime) ToJ1900() float64 {
	return dt.ToJulian() - 2415020.0
}

// ToJ2000 returns the modified Julian Date since J2000.0 (2000-01-01 12:00 TT).
func (dt DateTime) ToJ2000() float64 {
	return dt.ToJulian() - 2451545.0
}

// ToLocalMeanSiderealTime returns Local Mean Sidereal Time in radians [0, 2*pi) for observer longitude (radians).
func (dt DateTime) ToLocalMeanSiderealTime(lon float64) float64 {
	return WrapTwoPI(dt.ToGreenwichSiderealTime() + lon)
}

// String formats dt as `YYYY-MM-DD HH:MM:SS.ffffff UTC`.
func (dt DateTime) String() string {
	y, m, d := dt.Date()
	return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d.%06d UTC",
		y, m, d, dt.Hour(), dt.Minute(), dt.Second(), dt.Microsecond())
}
