package api

import (
	"time"

	"everpair/internal/clock"
)

func now() time.Time { return clock.Now() }

func today() time.Time { return clock.Today() }

func todayDate() Date { return Date(today().Format("2006-01-02")) }

func daysBetween(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

// ---- Jalali calendar (same arithmetic algorithm as the frontend) ----

func toJalali(gy, gm, gd int) (int, int, int) {
	gdm := []int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2 = gy + 1
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
	jy := -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	if days < 186 {
		return jy, 1 + days/31, 1 + days%31
	}
	return jy, 7 + (days-186)/30, 1 + (days-186)%30
}

func toGregorian(jy, jm, jd int) time.Time {
	jy += 1595
	days := -355668 + 365*jy + (jy/33)*8 + ((jy%33)+3)/4 + jd
	if jm < 7 {
		days += (jm - 1) * 31
	} else {
		days += (jm-7)*30 + 186
	}
	gy := 400 * (days / 146097)
	days %= 146097
	if days > 36524 {
		days--
		gy += 100 * (days / 36524)
		days %= 36524
		if days >= 365 {
			days++
		}
	}
	gy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		gy += (days - 1) / 365
		days = (days - 1) % 365
	}
	return time.Date(gy, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
}

func jalaliMonthLength(jy, jm int) int {
	switch {
	case jm <= 6:
		return 31
	case jm <= 11:
		return 30
	}
	t := toGregorian(jy, 12, 30)
	if _, m, d := toJalali(t.Year(), int(t.Month()), t.Day()); m == 12 && d == 30 {
		return 30
	}
	return 29
}

// nextOccurrence returns the next date (>= today) a yearly date falls on and how many years
// it marks, following the Jalali calendar the way Iranian birthdays and anniversaries are kept.
func nextOccurrence(d time.Time, yearly bool) (time.Time, int) {
	t := today()
	if !yearly {
		return d, 0
	}
	oy, om, od := toJalali(d.Year(), int(d.Month()), d.Day())
	ty, _, _ := toJalali(t.Year(), int(t.Month()), t.Day())
	for y := ty; y <= ty+1; y++ {
		cand := toGregorian(y, om, min(od, jalaliMonthLength(y, om)))
		if !cand.Before(t) {
			return cand, y - oy
		}
	}
	return d, 0
}
