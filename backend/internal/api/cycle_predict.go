package api

import (
	"math"
	"sort"
	"time"
)

// Cycle predictions are estimates from the user's own logs. They are never certain,
// especially for irregular cycles, and the UI says so.

type CycleSettings struct {
	Enabled   bool     `json:"enabled"`
	CycleLen  int      `json:"cycle_len"`
	PeriodLen int      `json:"period_len"`
	PMSDays   int      `json:"pms_days"`
	Share     bool     `json:"share"`
	Comforts  []string `json:"comforts"`
}

var defaultCycleSettings = CycleSettings{Enabled: true, CycleLen: 28, PeriodLen: 5, PMSDays: 5, Comforts: []string{}}

type PeriodLog struct {
	ID    string `json:"id"`
	Start Date   `json:"start"`
	End   Date   `json:"end"`
}

type CycleStatus struct {
	Phase       string `json:"phase"` // unknown | period | pms | late | normal
	CycleDay    int    `json:"cycle_day"`
	PeriodDay   int    `json:"period_day"`
	CycleLen    int    `json:"cycle_len"`
	PeriodLen   int    `json:"period_len"`
	NextStart   Date   `json:"next_start"`
	PMSStart    Date   `json:"pms_start"`
	ExpectedEnd Date   `json:"expected_end"`
	DaysToNext  int    `json:"days_to_next"`
	DaysToPMS   int    `json:"days_to_pms"`
	LateDays    int    `json:"late_days"`
	Irregular   bool   `json:"irregular"`
	Range       int    `json:"range"`   // +/- days of uncertainty on the next start
	AskEnd      bool   `json:"ask_end"` // period still open past its usual length
	Learned     bool   `json:"learned"` // lengths come from logged history, not defaults
}

func parseDay(d Date) time.Time {
	t, _ := time.Parse("2006-01-02", string(d))
	return t
}

func dayOf(t time.Time) Date { return Date(t.Format("2006-01-02")) }

// predictCycle estimates where the user is in her cycle. logs may be in any order.
func predictCycle(s CycleSettings, logs []PeriodLog, today time.Time) CycleStatus {
	st := CycleStatus{Phase: "unknown", CycleLen: s.CycleLen, PeriodLen: s.PeriodLen, Range: 2}
	if len(logs) == 0 {
		return st
	}
	sorted := append([]PeriodLog(nil), logs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })

	// Learn cycle length from the gaps between recent starts, ignoring implausible gaps.
	var gaps []float64
	for i := 1; i < len(sorted); i++ {
		if g := daysBetween(parseDay(sorted[i-1].Start), parseDay(sorted[i].Start)); g >= 15 && g <= 60 {
			gaps = append(gaps, float64(g))
		}
	}
	if len(gaps) > 6 {
		gaps = gaps[len(gaps)-6:]
	}
	if len(gaps) > 0 {
		mean, minG, maxG := 0.0, gaps[0], gaps[0]
		for _, g := range gaps {
			mean += g
			minG, maxG = math.Min(minG, g), math.Max(maxG, g)
		}
		mean /= float64(len(gaps))
		st.CycleLen, st.Learned = int(math.Round(mean)), true
		st.Irregular = maxG-minG > 7
		if st.Irregular {
			st.Range = int(math.Ceil((maxG - minG) / 2))
		}
	}

	// Learn period length from logs that have an end day.
	var lens []float64
	for _, l := range sorted {
		if l.End != "" {
			if n := daysBetween(parseDay(l.Start), parseDay(l.End)) + 1; n >= 2 && n <= 10 {
				lens = append(lens, float64(n))
			}
		}
	}
	if len(lens) > 0 {
		sum := 0.0
		for _, n := range lens {
			sum += n
		}
		st.PeriodLen = int(math.Round(sum / float64(len(lens))))
	}

	last := sorted[len(sorted)-1]
	start := parseDay(last.Start)
	sinceStart := daysBetween(start, today)
	st.CycleDay = sinceStart + 1
	next := start.AddDate(0, 0, st.CycleLen)
	pms := next.AddDate(0, 0, -s.PMSDays)
	st.NextStart, st.PMSStart = dayOf(next), dayOf(pms)
	st.ExpectedEnd = dayOf(start.AddDate(0, 0, st.PeriodLen-1))
	st.DaysToNext = daysBetween(today, next)
	st.DaysToPMS = daysBetween(today, pms)

	inPeriod := false
	switch {
	case sinceStart < 0:
	case last.End != "":
		inPeriod = !today.After(parseDay(last.End))
	default:
		// An open log counts as ongoing for up to 10 days.
		inPeriod = sinceStart < 10
		st.AskEnd = inPeriod && sinceStart+1 > st.PeriodLen
	}

	switch {
	case inPeriod:
		st.Phase, st.PeriodDay = "period", sinceStart+1
	case !today.Before(next):
		st.Phase, st.LateDays = "late", daysBetween(next, today)
	case !today.Before(pms):
		st.Phase = "pms"
	default:
		st.Phase = "normal"
	}
	return st
}
