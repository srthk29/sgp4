package sgp4

import (
	"fmt"
	"time"
)

// Tick constants matching libsgp4/TimeSpan.h (1 tick = 1 microsecond).
const (
	TicksPerDay         int64 = 86400000000
	TicksPerHour        int64 = 3600000000
	TicksPerMinute      int64 = 60000000
	TicksPerSecond      int64 = 1000000
	TicksPerMillisecond int64 = 1000
	TicksPerMicrosecond int64 = 1

	UnixEpochTicks int64 = 62135596800000000
	MaxValueTicks  int64 = 315537897599999999
	GregorianStart int64 = 49916304000000000
)

// TimeSpan represents a duration with microsecond precision.
type TimeSpan struct {
	ticks int64
}

// NewTimeSpanFromTicks constructs a TimeSpan from a raw microsecond tick count.
func NewTimeSpanFromTicks(ticks int64) TimeSpan {
	return TimeSpan{ticks: ticks}
}

// NewTimeSpanHMS constructs a TimeSpan from hours, minutes, and seconds.
func NewTimeSpanHMS(hours, minutes, seconds int) TimeSpan {
	return NewTimeSpan(0, hours, minutes, seconds, 0)
}

// NewTimeSpanDHMS constructs a TimeSpan from days, hours, minutes, and seconds.
func NewTimeSpanDHMS(days, hours, minutes, seconds int) TimeSpan {
	return NewTimeSpan(days, hours, minutes, seconds, 0)
}

// NewTimeSpan constructs a TimeSpan from days, hours, minutes, seconds, and microseconds.
func NewTimeSpan(days, hours, minutes, seconds, microseconds int) TimeSpan {
	ticks := int64(days)*TicksPerDay +
		(int64(hours)*3600+int64(minutes)*60+int64(seconds))*TicksPerSecond +
		int64(microseconds)*TicksPerMicrosecond
	return TimeSpan{ticks: ticks}
}

// TimeSpanFromDuration converts a standard library time.Duration (truncating sub-microsecond nanoseconds).
func TimeSpanFromDuration(d time.Duration) TimeSpan {
	return TimeSpan{ticks: d.Microseconds()}
}

// ToDuration converts the TimeSpan to a standard library time.Duration.
func (ts TimeSpan) ToDuration() time.Duration {
	return time.Duration(ts.ticks) * time.Microsecond
}

// Add returns ts + other.
func (ts TimeSpan) Add(other TimeSpan) TimeSpan {
	return TimeSpan{ticks: ts.ticks + other.ticks}
}

// Sub returns ts - other.
func (ts TimeSpan) Sub(other TimeSpan) TimeSpan {
	return TimeSpan{ticks: ts.ticks - other.ticks}
}

// Compare returns -1 if ts < other, 0 if ts == other, and 1 if ts > other.
func (ts TimeSpan) Compare(other TimeSpan) int {
	if ts.ticks < other.ticks {
		return -1
	}
	if ts.ticks > other.ticks {
		return 1
	}
	return 0
}

// Equals reports whether ts and other represent the same duration.
func (ts TimeSpan) Equals(other TimeSpan) bool {
	return ts.ticks == other.ticks
}

// Days returns the whole days component.
func (ts TimeSpan) Days() int {
	return int(ts.ticks / TicksPerDay)
}

// Hours returns the hours component (-23 to 23).
func (ts TimeSpan) Hours() int {
	return int(ts.ticks % TicksPerDay / TicksPerHour)
}

// Minutes returns the minutes component (-59 to 59).
func (ts TimeSpan) Minutes() int {
	return int(ts.ticks % TicksPerHour / TicksPerMinute)
}

// Seconds returns the seconds component (-59 to 59).
func (ts TimeSpan) Seconds() int {
	return int(ts.ticks % TicksPerMinute / TicksPerSecond)
}

// Milliseconds returns the milliseconds component (-999 to 999).
func (ts TimeSpan) Milliseconds() int {
	return int(ts.ticks % TicksPerSecond / TicksPerMillisecond)
}

// Microseconds returns the microseconds component (-999999 to 999999).
func (ts TimeSpan) Microseconds() int {
	return int(ts.ticks % TicksPerSecond / TicksPerMicrosecond)
}

// Ticks returns the raw microsecond tick count.
func (ts TimeSpan) Ticks() int64 {
	return ts.ticks
}

// TotalDays returns the total duration in fractional days.
func (ts TimeSpan) TotalDays() float64 {
	return float64(ts.ticks) / float64(TicksPerDay)
}

// TotalHours returns the total duration in fractional hours.
func (ts TimeSpan) TotalHours() float64 {
	return float64(ts.ticks) / float64(TicksPerHour)
}

// TotalMinutes returns the total duration in fractional minutes.
func (ts TimeSpan) TotalMinutes() float64 {
	return float64(ts.ticks) / float64(TicksPerMinute)
}

// TotalSeconds returns the total duration in fractional seconds.
func (ts TimeSpan) TotalSeconds() float64 {
	return float64(ts.ticks) / float64(TicksPerSecond)
}

// TotalMilliseconds returns the total duration in fractional milliseconds.
func (ts TimeSpan) TotalMilliseconds() float64 {
	return float64(ts.ticks) / float64(TicksPerMillisecond)
}

// TotalMicroseconds returns the total duration in microseconds.
func (ts TimeSpan) TotalMicroseconds() float64 {
	return float64(ts.ticks) / float64(TicksPerMicrosecond)
}

// String formats the TimeSpan as `[-]dd.hh:mm:ss[.ffffff]`.
func (ts TimeSpan) String() string {
	var sign string
	if ts.ticks < 0 {
		sign = "-"
	}
	absInt := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}
	days := absInt(ts.Days())
	hours := absInt(ts.Hours())
	minutes := absInt(ts.Minutes())
	seconds := absInt(ts.Seconds())
	micros := absInt(ts.Microseconds())

	var dayPrefix string
	if days != 0 {
		dayPrefix = fmt.Sprintf("%02d.", days)
	}
	if micros != 0 {
		return fmt.Sprintf("%s%s%02d:%02d:%02d.%06d", sign, dayPrefix, hours, minutes, seconds, micros)
	}
	return fmt.Sprintf("%s%s%02d:%02d:%02d", sign, dayPrefix, hours, minutes, seconds)
}
