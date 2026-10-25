package api

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestPredictCycle(t *testing.T) {
	s := defaultCycleSettings
	regular := []PeriodLog{
		{Start: "2026-07-01", End: "2026-07-05"},
		{Start: "2026-07-30", End: "2026-08-03"},
		{Start: "2026-08-28", End: "2026-09-01"},
		{Start: "2026-09-26", End: "2026-09-30"},
	}

	cases := []struct {
		name, today, phase string
		check              func(CycleStatus) bool
	}{
		{"no logs", "2026-10-01", "unknown", nil},
		{"learns 29-day cycle", "2026-10-10", "normal", func(c CycleStatus) bool {
			return c.CycleLen == 29 && c.Learned && c.NextStart == "2026-10-25" && c.PeriodLen == 5 && !c.Irregular
		}},
		{"pms window", "2026-10-21", "pms", func(c CycleStatus) bool { return c.PMSStart == "2026-10-20" && c.DaysToNext == 4 }},
		{"late", "2026-10-27", "late", func(c CycleStatus) bool { return c.LateDays == 2 }},
		{"in period", "2026-09-28", "period", func(c CycleStatus) bool { return c.PeriodDay == 3 }},
	}
	for _, tc := range cases {
		logs := regular
		if tc.name == "no logs" {
			logs = nil
		}
		if tc.name == "in period" {
			logs = regular[:3]
			logs = append(logs, PeriodLog{Start: "2026-09-26"})
		}
		got := predictCycle(s, logs, day(tc.today))
		if got.Phase != tc.phase || (tc.check != nil && !tc.check(got)) {
			t.Errorf("%s: got %+v", tc.name, got)
		}
	}

	// An open period past its usual length asks whether it ended.
	open := append(append([]PeriodLog{}, regular[:3]...), PeriodLog{Start: "2026-09-26"})
	if got := predictCycle(s, open, day("2026-10-02")); got.Phase != "period" || !got.AskEnd {
		t.Errorf("open period: got %+v", got)
	}

	// Widely varying gaps are flagged as irregular with a wider range.
	irregular := []PeriodLog{{Start: "2026-05-01"}, {Start: "2026-05-24"}, {Start: "2026-06-30"}, {Start: "2026-07-25"}}
	if got := predictCycle(s, irregular, day("2026-08-01")); !got.Irregular || got.Range < 3 {
		t.Errorf("irregular: got %+v", got)
	}
}
