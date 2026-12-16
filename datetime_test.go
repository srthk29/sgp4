package sgp4

import (
	"strings"
	"testing"
	"time"
)

func mustDT(t *testing.T, year, month, day int) DateTime {
	t.Helper()
	dt, err := NewDateTimeYMD(year, month, day)
	if err != nil {
		t.Fatalf("NewDateTimeYMD(%d,%d,%d): %v", year, month, day, err)
	}
	return dt
}

func mustDTFull(t *testing.T, year, month, day, hour, minute, second, us int) DateTime {
	t.Helper()
	dt, err := NewDateTime(year, month, day, hour, minute, second, us)
	if err != nil {
		t.Fatalf("NewDateTime: %v", err)
	}
	return dt
}

func TestDateTimeConstruction(t *testing.T) {
	t.Run("Default", func(t *testing.T) {
		var dt DateTime
		if dt.Year() != 1 || dt.Month() != 1 || dt.Day() != 1 ||
			dt.Hour() != 0 || dt.Minute() != 0 || dt.Second() != 0 || dt.Microsecond() != 0 {
			t.Fatalf("unexpected default DateTime: %s", dt.String())
		}
	})
	t.Run("YearMonthDay", func(t *testing.T) {
		dt := mustDT(t, 2024, 6, 15)
		if dt.Year() != 2024 || dt.Month() != 6 || dt.Day() != 15 {
			t.Fatalf("unexpected date: %s", dt.String())
		}
	})
	t.Run("FullDateTime", func(t *testing.T) {
		dt := mustDTFull(t, 2024, 6, 15, 12, 30, 45, 500000)
		if dt.Year() != 2024 || dt.Month() != 6 || dt.Day() != 15 ||
			dt.Hour() != 12 || dt.Minute() != 30 || dt.Second() != 45 || dt.Microsecond() != 500000 {
			t.Fatalf("unexpected DateTime: %s", dt.String())
		}
	})
	t.Run("YearDayOfYear", func(t *testing.T) {
		dt, err := NewDateTimeFromDOY(2024, 167.0)
		if err != nil {
			t.Fatalf("NewDateTimeFromDOY: %v", err)
		}
		if dt.Year() != 2024 || dt.Month() != 6 || dt.Day() != 15 {
			t.Fatalf("unexpected DateTime: %s", dt.String())
		}
	})
	t.Run("TimeRoundTrip", func(t *testing.T) {
		src := time.Date(2024, 6, 15, 12, 30, 45, 123456000, time.UTC)
		dt, err := DateTimeFromTime(src)
		if err != nil {
			t.Fatalf("DateTimeFromTime: %v", err)
		}
		if !dt.ToTime().Equal(src) {
			t.Fatalf("got %v, want %v", dt.ToTime(), src)
		}
	})
}

func TestDateTimeCalendarHelpers(t *testing.T) {
	t.Run("KnownLeapYears", func(t *testing.T) {
		for _, y := range []int{2000, 2024, 1996, 4, 400, 800} {
			if !IsLeapYear(y) {
				t.Fatalf("expected %d to be leap year", y)
			}
		}
	})
	t.Run("NonLeapYears", func(t *testing.T) {
		for _, y := range []int{1900, 2023, 2100, 1} {
			if IsLeapYear(y) {
				t.Fatalf("expected %d not to be leap year", y)
			}
		}
	})
	t.Run("DaysInMonthCommon", func(t *testing.T) {
		want := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
		for m := 1; m <= 12; m++ {
			if got := DaysInMonth(2023, m); got != want[m] {
				t.Fatalf("2023-%02d: got %d, want %d", m, got, want[m])
			}
		}
	})
	t.Run("DaysInMonthLeap", func(t *testing.T) {
		if DaysInMonth(2024, 2) != 29 || DaysInMonth(2000, 2) != 29 {
			t.Fatalf("expected 29 days in leap Feb")
		}
	})
	t.Run("IsValidYearMonthDay", func(t *testing.T) {
		for _, c := range []struct{ y, m, d int }{
			{2024, 6, 15}, {1, 1, 1}, {9999, 12, 31},
		} {
			if !IsValidYearMonthDay(c.y, c.m, c.d) {
				t.Fatalf("expected valid: %+v", c)
			}
		}
		for _, c := range []struct{ y, m, d int }{
			{0, 1, 1}, {10000, 1, 1}, {2024, 0, 1}, {2024, 13, 1}, {2024, 1, 0}, {2024, 1, 32}, {2023, 2, 29},
		} {
			if IsValidYearMonthDay(c.y, c.m, c.d) {
				t.Fatalf("expected invalid: %+v", c)
			}
		}
	})
	t.Run("DayOfYear", func(t *testing.T) {
		if DayOfYear(2024, 1, 1) != 1 || DayOfYear(2024, 12, 31) != 366 || DayOfYear(2023, 12, 31) != 365 {
			t.Fatalf("unexpected DayOfYear")
		}
	})
	t.Run("DayOfWeek", func(t *testing.T) {
		if mustDT(t, 2024, 6, 15).DayOfWeek() != 6 ||
			mustDT(t, 2024, 6, 14).DayOfWeek() != 5 ||
			mustDT(t, 2024, 6, 16).DayOfWeek() != 0 {
			t.Fatalf("unexpected DayOfWeek")
		}
	})
}

func TestDateTimeArithmeticAndJulian(t *testing.T) {
	t.Run("AddDays", func(t *testing.T) {
		res := mustDT(t, 2024, 1, 1).AddDays(1.0)
		if res.Year() != 2024 || res.Month() != 1 || res.Day() != 2 {
			t.Fatalf("got %s", res.String())
		}
	})
	t.Run("AddSeconds", func(t *testing.T) {
		res := mustDT(t, 2024, 1, 1).AddSeconds(3661.0)
		if res.Hour() != 1 || res.Minute() != 1 || res.Second() != 1 {
			t.Fatalf("got %s", res.String())
		}
	})
	t.Run("AddMonths", func(t *testing.T) {
		res := mustDT(t, 2024, 1, 15).AddMonths(1)
		if res.Year() != 2024 || res.Month() != 2 || res.Day() != 15 {
			t.Fatalf("got %s", res.String())
		}
	})
	t.Run("AddMonthsEndOfMonth", func(t *testing.T) {
		res := mustDT(t, 2024, 1, 31).AddMonths(1)
		if res.Year() != 2024 || res.Month() != 2 || res.Day() != 29 {
			t.Fatalf("got %s", res.String())
		}
	})
	t.Run("AddYears", func(t *testing.T) {
		res := mustDT(t, 2024, 2, 29).AddYears(1)
		if res.Year() != 2025 || res.Month() != 2 || res.Day() != 28 {
			t.Fatalf("got %s", res.String())
		}
	})
	t.Run("JulianEpochs", func(t *testing.T) {
		dt := mustDTFull(t, 2000, 1, 1, 12, 0, 0, 0)
		assertNear(t, dt.ToJulian(), 2451545.0, 1e-6, "ToJulian")
		assertNear(t, dt.ToJ1900(), 36525.0, 1e-6, "ToJ1900")
		assertNear(t, dt.ToJ2000(), 0.0, 1e-6, "ToJ2000")
	})
	t.Run("CompareAndTimeSpanOps", func(t *testing.T) {
		dt1 := mustDT(t, 2024, 6, 15)
		dt2 := mustDT(t, 2024, 6, 15)
		dt3 := mustDT(t, 2024, 6, 16)
		if !dt1.Equals(dt2) || dt1.Equals(dt3) || dt1.Compare(dt3) >= 0 || dt3.Compare(dt1) <= 0 {
			t.Fatalf("comparison mismatch")
		}

		jan1 := mustDT(t, 2024, 1, 1)
		jan2 := mustDT(t, 2024, 1, 2)
		ts := NewTimeSpanDHMS(1, 0, 0, 0)
		if jan1.Add(ts).Day() != 2 || jan2.SubTimeSpan(ts).Day() != 1 || jan2.Sub(jan1).Days() != 1 {
			t.Fatalf("timespan arithmetic mismatch")
		}
	})
	t.Run("TimeOfDayAndString", func(t *testing.T) {
		dt := mustDTFull(t, 2024, 1, 1, 12, 30, 45, 0)
		tod := dt.TimeOfDay()
		if tod.Hours() != 12 || tod.Minutes() != 30 || tod.Seconds() != 45 {
			t.Fatalf("unexpected TimeOfDay: %s", tod.String())
		}

		dt2 := mustDTFull(t, 2024, 6, 15, 12, 30, 45, 123456)
		s := dt2.String()
		for _, sub := range []string{"2024", "06", "15", "12:30:45"} {
			if !strings.Contains(s, sub) {
				t.Fatalf("expected %q in %q", sub, s)
			}
		}
	})
	t.Run("RoundTripFullRange", func(t *testing.T) {
		for m := 1; m <= 12; m++ {
			for d := 1; d <= DaysInMonth(2024, m); d++ {
				dt := mustDTFull(t, 2024, m, d, 23, 59, 59, 999999)
				if dt.Year() != 2024 || dt.Month() != m || dt.Day() != d ||
					dt.Hour() != 23 || dt.Minute() != 59 || dt.Second() != 59 || dt.Microsecond() != 999999 {
					t.Fatalf("round-trip failed at 2024-%02d-%02d: %s", m, d, dt.String())
				}
			}
		}
	})
	t.Run("LeapYearBoundary", func(t *testing.T) {
		dt := mustDT(t, 2000, 2, 29)
		if dt.Year() != 2000 || dt.Month() != 2 || dt.Day() != 29 {
			t.Fatalf("got %s", dt.String())
		}
	})
}
