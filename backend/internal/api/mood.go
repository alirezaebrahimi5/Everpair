package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// Mood is a daily self check-in. It is a reflection tool, not a health measurement.
type Mood struct {
	UserID string   `json:"user_id"`
	Day    Date     `json:"day"`
	Mood   int      `json:"mood"`   // 1 (bad) .. 5 (great)
	Energy int      `json:"energy"` // 1 tired, 2 normal, 3 energetic
	Stress int      `json:"stress"` // 0 not given, 1 low .. 3 high
	Tags   []string `json:"tags"`
	Note   string   `json:"note"`
	Shared bool     `json:"shared"`
}

var moodTags = []string{"work", "study", "sleep", "health", "family", "friends", "money", "exercise", "weather", "us", "period"}

const moodCols = `user_id, day, mood, energy, stress, tags, note, shared`

func scanMood(row pgx.Row) (Mood, error) {
	var m Mood
	err := row.Scan(&m.UserID, &m.Day, &m.Mood, &m.Energy, &m.Stress, &m.Tags, &m.Note, &m.Shared)
	return m, err
}

// moodsSince returns the user's own check-ins plus the partner's shared ones.
func (s *Server) moodsSince(ctx context.Context, u *User, since time.Time) (mine, partner []Mood, err error) {
	rows, err := s.db.Query(ctx, `SELECT `+moodCols+` FROM moods
		WHERE couple_id=$1 AND day >= $2 AND (user_id=$3 OR shared) ORDER BY day DESC`, u.CoupleID, since, u.ID)
	if err != nil {
		return nil, nil, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Mood, error) { return scanMood(r) })
	if err != nil {
		return nil, nil, err
	}
	mine, partner = []Mood{}, []Mood{}
	for _, m := range all {
		if m.UserID == u.ID {
			mine = append(mine, m)
		} else {
			partner = append(partner, m)
		}
	}
	return mine, partner, nil
}

func (s *Server) listMoods(w http.ResponseWriter, r *http.Request, u *User) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil {
		days = 30
	}
	days = clamp(days, 7, 366)
	limited := false
	if days > 7 && !s.isPro(r.Context(), u) {
		days, limited = 7, true
	}
	mine, partner, err := s.moodsSince(r.Context(), u, today().AddDate(0, 0, -days+1))
	if err != nil {
		fail(w, err)
		return
	}
	// The last sharing choice becomes the default for the next check-in.
	shareDefault := false
	s.db.QueryRow(r.Context(), `SELECT shared FROM moods WHERE user_id=$1 ORDER BY day DESC LIMIT 1`, u.ID).Scan(&shareDefault)
	writeJSON(w, http.StatusOK, map[string]any{
		"today": todayDate(), "mine": mine, "partner": partner, "share_default": shareDefault, "tags": moodTags, "limited": limited,
	})
}

func (s *Server) saveTodayMood(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Mood   int      `json:"mood"`
		Energy int      `json:"energy"`
		Stress int      `json:"stress"`
		Tags   []string `json:"tags"`
		Note   string   `json:"note"`
		Shared bool     `json:"shared"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if in.Mood < 1 || in.Mood > 5 {
		fail(w, badRequest("حال امروزت را انتخاب کن"))
		return
	}
	note, err := clean(in.Note, 500, "یادداشت", false)
	if err != nil {
		fail(w, err)
		return
	}
	tags := []string{}
	for _, t := range in.Tags {
		if oneOf(t, moodTags...) && len(tags) < 6 {
			tags = append(tags, t)
		}
	}
	m, err := scanMood(s.db.QueryRow(r.Context(), `
		INSERT INTO moods(user_id, couple_id, day, mood, energy, stress, tags, note, shared)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (user_id, day) DO UPDATE SET mood=EXCLUDED.mood, energy=EXCLUDED.energy, stress=EXCLUDED.stress,
			tags=EXCLUDED.tags, note=EXCLUDED.note, shared=EXCLUDED.shared, couple_id=EXCLUDED.couple_id, updated_at=now()
		RETURNING `+moodCols,
		u.ID, u.CoupleID, today(), in.Mood, clamp(in.Energy, 1, 3), clamp(in.Stress, 0, 3), tags, note, in.Shared))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
