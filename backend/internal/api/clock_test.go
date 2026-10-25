package api

import (
	"testing"
	"time"
)

func TestJalaliRoundTrip(t *testing.T) {
	cases := map[string][3]int{
		"2026-03-21": {1405, 1, 1},
		"2025-03-21": {1404, 1, 1},
		"2026-10-25": {1405, 8, 3},
		"1996-11-02": {1375, 8, 12},
		"2025-03-20": {1403, 12, 30}, // 1403 is a leap year
	}
	for iso, want := range cases {
		g, _ := time.Parse("2006-01-02", iso)
		y, m, d := toJalali(g.Year(), int(g.Month()), g.Day())
		if [3]int{y, m, d} != want {
			t.Errorf("toJalali(%s) = %d/%d/%d, want %v", iso, y, m, d, want)
		}
	}
	for g := time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC); g.Year() < 2100; g = g.AddDate(0, 0, 1) {
		y, m, d := toJalali(g.Year(), int(g.Month()), g.Day())
		if back := toGregorian(y, m, d); !back.Equal(g) {
			t.Fatalf("round trip %s -> %d/%d/%d -> %s", g.Format("2006-01-02"), y, m, d, back.Format("2006-01-02"))
		}
	}
	if jalaliMonthLength(1403, 12) != 30 || jalaliMonthLength(1404, 12) != 29 {
		t.Error("leap year month length wrong")
	}
}

func TestWeekStartsSaturday(t *testing.T) {
	for _, tc := range [][2]string{{"2026-10-24", "2026-10-24"}, {"2026-10-25", "2026-10-24"}, {"2026-10-30", "2026-10-24"}, {"2026-10-31", "2026-10-31"}} {
		d, _ := time.Parse("2006-01-02", tc[0])
		if got := weekStart(d).Format("2006-01-02"); got != tc[1] {
			t.Errorf("weekStart(%s) = %s, want %s", tc[0], got, tc[1])
		}
	}
}
