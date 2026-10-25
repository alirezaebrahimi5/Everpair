package api

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

var cycleSymptoms = []string{"cramps", "headache", "fatigue", "bloating", "mood_swings", "cravings", "back_pain", "insomnia", "acne"}

// loadCycle returns the user's settings (nil when she never set tracking up) and her period logs, newest first.
func (s *Server) loadCycle(ctx context.Context, userID string) (*CycleSettings, []PeriodLog, error) {
	var cs CycleSettings
	err := s.db.QueryRow(ctx, `SELECT enabled, cycle_len, period_len, pms_days, share, comforts FROM cycle_settings WHERE user_id=$1`, userID).
		Scan(&cs.Enabled, &cs.CycleLen, &cs.PeriodLen, &cs.PMSDays, &cs.Share, &cs.Comforts)
	if err == pgx.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT id, start_day, end_day FROM periods WHERE user_id=$1 ORDER BY start_day DESC LIMIT 24`, userID)
	if err != nil {
		return nil, nil, err
	}
	logs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (PeriodLog, error) {
		var l PeriodLog
		err := r.Scan(&l.ID, &l.Start, &l.End)
		return l, err
	})
	return &cs, logs, err
}

// sharedCycle is what a partner may see: phase and predicted dates, never symptoms or notes.
type sharedCycle struct {
	Name     string      `json:"name"`
	Status   CycleStatus `json:"status"`
	Comforts []string    `json:"comforts"`
}

func (s *Server) partnerCycle(ctx context.Context, p *User) (*sharedCycle, error) {
	if p == nil {
		return nil, nil
	}
	cs, logs, err := s.loadCycle(ctx, p.ID)
	if err != nil || cs == nil || !cs.Enabled || !cs.Share {
		return nil, err
	}
	return &sharedCycle{Name: p.Name, Status: predictCycle(*cs, logs, today()), Comforts: cs.Comforts}, nil
}

type CycleDay struct {
	Day      Date     `json:"day"`
	Flow     int      `json:"flow"`
	Symptoms []string `json:"symptoms"`
}

func (s *Server) getCycle(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	cs, logs, err := s.loadCycle(ctx, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	out := map[string]any{"setup": cs != nil, "symptom_options": cycleSymptoms}
	if cs != nil {
		rows, err := s.db.Query(ctx, `SELECT day, flow, symptoms FROM cycle_days WHERE user_id=$1 AND day >= $2 ORDER BY day DESC`,
			u.ID, today().AddDate(0, 0, -13))
		if err != nil {
			fail(w, err)
			return
		}
		days, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (CycleDay, error) {
			var d CycleDay
			err := r.Scan(&d.Day, &d.Flow, &d.Symptoms)
			return d, err
		})
		if err != nil {
			fail(w, err)
			return
		}
		out["settings"], out["periods"], out["days"] = cs, logs, days
		out["status"] = predictCycle(*cs, logs, today())
	}
	p, err := s.partnerOf(ctx, u)
	if err != nil {
		fail(w, err)
		return
	}
	if out["partner"], err = s.partnerCycle(ctx, p); err != nil {
		fail(w, err)
		return
	}
	out["today"] = todayDate()
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) saveCycleSettings(w http.ResponseWriter, r *http.Request, u *User) {
	var in CycleSettings
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	comforts, err := cleanComforts(in.Comforts)
	if err != nil {
		fail(w, err)
		return
	}
	_, err = s.db.Exec(r.Context(), `
		INSERT INTO cycle_settings(user_id, enabled, cycle_len, period_len, pms_days, share, comforts)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (user_id) DO UPDATE SET enabled=EXCLUDED.enabled, cycle_len=EXCLUDED.cycle_len, period_len=EXCLUDED.period_len,
			pms_days=EXCLUDED.pms_days, share=EXCLUDED.share, comforts=EXCLUDED.comforts, updated_at=now()`,
		u.ID, in.Enabled, clamp(in.CycleLen, 20, 45), clamp(in.PeriodLen, 2, 10), clamp(in.PMSDays, 0, 10), in.Share, comforts)
	if err != nil {
		fail(w, err)
		return
	}
	s.getCycle(w, r, u)
}

func cycleDayParam(raw string) (time.Time, error) {
	if raw == "" {
		return today(), nil
	}
	d, err := time.Parse("2006-01-02", raw)
	if err != nil || d.After(today()) || d.Before(today().AddDate(-1, 0, 0)) {
		return d, badRequest("تاریخ نامعتبر است")
	}
	return d, nil
}

// startPeriod logs a new period. A previous log left open is closed at its usual length.
func (s *Server) startPeriod(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Day string `json:"day"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	d, err := cycleDayParam(in.Day)
	if err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	cs, _, err := s.loadCycle(ctx, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	if cs == nil {
		fail(w, badRequest("اول تقویم چرخه را فعال کن"))
		return
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE periods SET end_day = LEAST(start_day + ($3::int - 1), $2::date - 1)
			WHERE user_id=$1 AND end_day IS NULL AND start_day < $2`, u.ID, d, cs.PeriodLen); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO periods(id, user_id, start_day) VALUES ($1,$2,$3) ON CONFLICT (user_id, start_day) DO NOTHING`,
			newID(), u.ID, d)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.getCycle(w, r, u)
}

func (s *Server) endPeriod(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Day string `json:"day"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	d, err := cycleDayParam(in.Day)
	if err != nil {
		fail(w, err)
		return
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE periods SET end_day=$2 WHERE id = (
		SELECT id FROM periods WHERE user_id=$1 AND start_day <= $2 ORDER BY start_day DESC LIMIT 1)`, u.ID, d)
	if err != nil {
		fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, badRequest("پریودی برای پایان دادن ثبت نشده"))
		return
	}
	s.getCycle(w, r, u)
}

func (s *Server) deletePeriod(w http.ResponseWriter, r *http.Request, u *User) {
	if _, err := s.db.Exec(r.Context(), `DELETE FROM periods WHERE id=$1 AND user_id=$2`, r.PathValue("id"), u.ID); err != nil {
		fail(w, err)
		return
	}
	s.getCycle(w, r, u)
}

func (s *Server) saveCycleDay(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Flow     int      `json:"flow"`
		Symptoms []string `json:"symptoms"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	symptoms := []string{}
	for _, sy := range in.Symptoms {
		if oneOf(sy, cycleSymptoms...) {
			symptoms = append(symptoms, sy)
		}
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO cycle_days(user_id, day, flow, symptoms) VALUES ($1,$2,$3,$4)
		ON CONFLICT (user_id, day) DO UPDATE SET flow=EXCLUDED.flow, symptoms=EXCLUDED.symptoms`,
		u.ID, today(), clamp(in.Flow, 0, 3), symptoms); err != nil {
		fail(w, err)
		return
	}
	s.getCycle(w, r, u)
}

// cleanComforts keeps known catalog keys and her own short free-text items, without duplicates.
func cleanComforts(in []string) ([]string, error) {
	out, seen := []string{}, map[string]bool{}
	for _, c := range in {
		if _, known := comfortWords[c]; !known {
			var err error
			if c, err = clean(c, 30, "مورد دلخواه", false); err != nil {
				return nil, err
			}
		}
		if c == "" || seen[c] {
			continue
		}
		if len(out) == 24 {
			return nil, badRequest("حداکثر ۲۴ مورد را می‌توانی انتخاب کنی")
		}
		seen[c] = true
		out = append(out, c)
	}
	return out, nil
}
