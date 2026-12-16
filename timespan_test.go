package sgp4

import (
	"testing"
	"time"
)

func TestTimeSpanConstruction(t *testing.T) {
	t.Run("DefaultTicks", func(t *testing.T) {
		ts := NewTimeSpanFromTicks(0)
		if ts.Days() != 0 || ts.Hours() != 0 || ts.Minutes() != 0 || ts.Seconds() != 0 || ts.Microseconds() != 0 {
			t.Fatalf("unexpected components: %+v", ts)
		}
	})
	t.Run("HoursMinutesSeconds", func(t *testing.T) {
		ts := NewTimeSpanHMS(1, 30, 45)
		if ts.Hours() != 1 || ts.Minutes() != 30 || ts.Seconds() != 45 {
			t.Fatalf("unexpected HMS: %d:%d:%d", ts.Hours(), ts.Minutes(), ts.Seconds())
		}
		assertFloatEqual(t, ts.TotalSeconds(), 5445.0, "TotalSeconds")
	})
	t.Run("DaysHoursMinutesSeconds", func(t *testing.T) {
		ts := NewTimeSpanDHMS(2, 3, 30, 45)
		if ts.Days() != 2 || ts.Hours() != 3 || ts.Minutes() != 30 || ts.Seconds() != 45 {
			t.Fatalf("unexpected DHMS: %d.%d:%d:%d", ts.Days(), ts.Hours(), ts.Minutes(), ts.Seconds())
		}
		want := 2.0 + 3.0/24.0 + 30.0/1440.0 + 45.0/86400.0
		assertFloatEqual(t, ts.TotalDays(), want, "TotalDays")
	})
	t.Run("WithMicroseconds", func(t *testing.T) {
		ts := NewTimeSpan(0, 0, 0, 1, 500000)
		if ts.Seconds() != 1 || ts.Microseconds() != 500000 {
			t.Fatalf("got s=%d us=%d", ts.Seconds(), ts.Microseconds())
		}
	})
}

func TestTimeSpanComponents(t *testing.T) {
	t.Run("MixedValues", func(t *testing.T) {
		ts := NewTimeSpan(1, 2, 3, 4, 5)
		if ts.Days() != 1 || ts.Hours() != 2 || ts.Minutes() != 3 || ts.Seconds() != 4 || ts.Microseconds() != 5 {
			t.Fatalf("got %d %d %d %d %d", ts.Days(), ts.Hours(), ts.Minutes(), ts.Seconds(), ts.Microseconds())
		}
	})
	t.Run("Overflow", func(t *testing.T) {
		ts := NewTimeSpan(0, 25, 0, 0, 0)
		if ts.Days() != 1 || ts.Hours() != 1 {
			t.Fatalf("got d=%d h=%d", ts.Days(), ts.Hours())
		}
	})
}

func TestTimeSpanTotal(t *testing.T) {
	assertFloatEqual(t, NewTimeSpanDHMS(1, 0, 0, 0).TotalDays(), 1.0, "TotalDays")
	assertFloatEqual(t, NewTimeSpanDHMS(0, 1, 0, 0).TotalHours(), 1.0, "TotalHours")
	assertFloatEqual(t, NewTimeSpanDHMS(0, 0, 1, 0).TotalMinutes(), 1.0, "TotalMinutes")
	assertFloatEqual(t, NewTimeSpanDHMS(0, 0, 0, 1).TotalSeconds(), 1.0, "TotalSeconds")
}

func TestTimeSpanArithmeticAndCompare(t *testing.T) {
	t.Run("Add", func(t *testing.T) {
		ts1 := NewTimeSpanDHMS(1, 0, 0, 0)
		ts2 := NewTimeSpanDHMS(0, 12, 0, 0)
		res := ts1.Add(ts2)
		if res.Days() != 1 || res.Hours() != 12 {
			t.Fatalf("got %d.%d", res.Days(), res.Hours())
		}
	})
	t.Run("Sub", func(t *testing.T) {
		ts1 := NewTimeSpanDHMS(2, 0, 0, 0)
		ts2 := NewTimeSpanDHMS(1, 0, 0, 0)
		res := ts1.Sub(ts2)
		if res.Days() != 1 {
			t.Fatalf("got %d", res.Days())
		}
	})
	t.Run("CompareEqual", func(t *testing.T) {
		ts1 := NewTimeSpanDHMS(1, 0, 0, 0)
		ts2 := NewTimeSpanDHMS(1, 0, 0, 0)
		if !ts1.Equals(ts2) || ts1.Compare(ts2) != 0 {
			t.Fatalf("expected equal")
		}
	})
	t.Run("CompareLessThan", func(t *testing.T) {
		ts1 := NewTimeSpanDHMS(1, 0, 0, 0)
		ts2 := NewTimeSpanDHMS(2, 0, 0, 0)
		if ts1.Compare(ts2) >= 0 || ts1.Equals(ts2) {
			t.Fatalf("expected ts1 < ts2")
		}
	})
	t.Run("CompareGreaterThan", func(t *testing.T) {
		ts1 := NewTimeSpanDHMS(2, 0, 0, 0)
		ts2 := NewTimeSpanDHMS(1, 0, 0, 0)
		if ts1.Compare(ts2) <= 0 || ts1.Equals(ts2) {
			t.Fatalf("expected ts1 > ts2")
		}
	})
}

func TestTimeSpanStringAndMisc(t *testing.T) {
	cases := []struct {
		name string
		ts   TimeSpan
		want string
	}{
		{"Days", NewTimeSpanDHMS(1, 0, 0, 0), "01.00:00:00"},
		{"HoursMinutesSeconds", NewTimeSpanDHMS(0, 12, 30, 45), "12:30:45"},
		{"Negative", NewTimeSpanFromTicks(-3600000000), "-01:00:00"},
		{"WithMicroseconds", NewTimeSpan(0, 0, 0, 1, 500000), "00:00:01.500000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.ts.String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("TicksRoundTrip", func(t *testing.T) {
		const ticks int64 = 123456789
		if got := NewTimeSpanFromTicks(ticks).Ticks(); got != ticks {
			t.Fatalf("got %d, want %d", got, ticks)
		}
	})
	t.Run("NegativeDays", func(t *testing.T) {
		ts := NewTimeSpanDHMS(-1, 0, 0, 0)
		if ts.Days() != -1 {
			t.Fatalf("got %d, want -1", ts.Days())
		}
	})
	t.Run("NegativeTotalSeconds", func(t *testing.T) {
		ts := NewTimeSpanDHMS(0, 0, -1, 0)
		assertFloatEqual(t, ts.TotalSeconds(), -60.0, "TotalSeconds")
	})
	t.Run("DurationRoundTrip", func(t *testing.T) {
		d := 3*time.Hour + 15*time.Minute + 42*time.Second + 123*time.Microsecond
		ts := TimeSpanFromDuration(d)
		if ts.ToDuration() != d {
			t.Fatalf("got %v, want %v", ts.ToDuration(), d)
		}
	})
}
