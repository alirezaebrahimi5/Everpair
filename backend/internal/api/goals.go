package api

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// "Let's grow together": shared goals both partners check in to. Progress is counted per day or
// per week (weeks start on Saturday, as in Iran); missing a period costs nothing, by design.

var goalMilestones = []int{1, 5, 10, 25, 50, 100, 200}

type GoalCheckin struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Day    Date   `json:"day"`
	Note   string `json:"note"`
	Rating int    `json:"rating"`
	Photo  string `json:"photo_id"`
}

type GoalWeek struct {
	Start  Date           `json:"start"`
	Counts map[string]int `json:"counts"`
}

type Goal struct {
	ID            string          `json:"id"`
	CreatedBy     string          `json:"created_by"`
	Title         string          `json:"title"`
	Icon          string          `json:"icon"`
	Cadence       string          `json:"cadence"`
	Target        int             `json:"target"`
	Archived      bool            `json:"archived"`
	CreatedAt     time.Time       `json:"created_at"`
	Progress      map[string]int  `json:"progress"` // check-ins per user in the current day/week
	DoneToday     map[string]bool `json:"done_today"`
	Together      int             `json:"together"` // days both partners checked in
	Total         int             `json:"total"`
	Milestones    []int           `json:"milestones"`
	NextMilestone int             `json:"next_milestone"`
	Checkins      []GoalCheckin   `json:"checkins,omitempty"`
	Weeks         []GoalWeek      `json:"weeks,omitempty"`
}

// weekStart returns the Saturday that starts d's week.
func weekStart(d time.Time) time.Time { return d.AddDate(0, 0, -((int(d.Weekday()) + 1) % 7)) }

func (s *Server) requirePro(ctx context.Context, u *User, feature string) error {
	if !s.isPro(ctx, u) {
		return proRequired(feature)
	}
	return nil
}

// loadGoals returns the couple's goals with progress; detail adds check-ins and an 8-week history.
func (s *Server) loadGoals(ctx context.Context, u *User, id string, archived bool) ([]Goal, error) {
	rows, err := s.db.Query(ctx, `SELECT id, created_by, title, icon, cadence, target, archived, created_at FROM goals
		WHERE couple_id=$1 AND ($2 = '' OR id = $2) AND ($2 <> '' OR archived = $3) ORDER BY created_at`, u.CoupleID, id, archived)
	if err != nil {
		return nil, err
	}
	goals, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Goal, error) {
		var g Goal
		err := r.Scan(&g.ID, &g.CreatedBy, &g.Title, &g.Icon, &g.Cadence, &g.Target, &g.Archived, &g.CreatedAt)
		return g, err
	})
	if err != nil || len(goals) == 0 {
		return goals, err
	}

	rows, err = s.db.Query(ctx, `SELECT c.goal_id, c.id, c.user_id, c.day, c.note, c.rating, c.photo_id
		FROM goal_checkins c JOIN goals g ON g.id = c.goal_id
		WHERE g.couple_id=$1 AND ($2 = '' OR g.id = $2) ORDER BY c.day DESC, c.created_at DESC`, u.CoupleID, id)
	if err != nil {
		return nil, err
	}
	byGoal := map[string][]GoalCheckin{}
	for rows.Next() {
		var gid string
		var c GoalCheckin
		if err := rows.Scan(&gid, &c.ID, &c.UserID, &c.Day, &c.Note, &c.Rating, &c.Photo); err != nil {
			return nil, err
		}
		byGoal[gid] = append(byGoal[gid], c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	t := today()
	week := weekStart(t)
	for i := range goals {
		g := &goals[i]
		g.Progress, g.DoneToday, g.Milestones = map[string]int{}, map[string]bool{}, []int{}
		perDay := map[Date]map[string]bool{}
		for _, c := range byGoal[g.ID] {
			d := parseDay(c.Day)
			if (g.Cadence == "daily" && d.Equal(t)) || (g.Cadence == "weekly" && !d.Before(week)) {
				g.Progress[c.UserID]++
			}
			if d.Equal(t) {
				g.DoneToday[c.UserID] = true
			}
			if perDay[c.Day] == nil {
				perDay[c.Day] = map[string]bool{}
			}
			perDay[c.Day][c.UserID] = true
		}
		g.Total = len(byGoal[g.ID])
		for _, users := range perDay {
			if len(users) >= 2 {
				g.Together++
			}
		}
		for _, m := range goalMilestones {
			if g.Together >= m {
				g.Milestones = append(g.Milestones, m)
			} else if g.NextMilestone == 0 {
				g.NextMilestone = m
			}
		}
		if id != "" {
			g.Checkins = byGoal[g.ID]
			if len(g.Checkins) > 60 {
				g.Checkins = g.Checkins[:60]
			}
			for w := 7; w >= 0; w-- {
				start := week.AddDate(0, 0, -7*w)
				gw := GoalWeek{Start: dayOf(start), Counts: map[string]int{}}
				for _, c := range byGoal[g.ID] {
					if d := parseDay(c.Day); !d.Before(start) && d.Before(start.AddDate(0, 0, 7)) {
						gw.Counts[c.UserID]++
					}
				}
				g.Weeks = append(g.Weeks, gw)
			}
		}
	}
	return goals, nil
}

func (s *Server) listGoals(w http.ResponseWriter, r *http.Request, u *User) {
	if err := s.requirePro(r.Context(), u, "goals"); err != nil {
		fail(w, err)
		return
	}
	goals, err := s.loadGoals(r.Context(), u, "", r.URL.Query().Get("archived") == "1")
	if err != nil {
		fail(w, err)
		return
	}
	// Goals that still need a check-in this period come first.
	sort.SliceStable(goals, func(i, j int) bool {
		return goals[i].Progress[u.ID] < goals[i].Target && goals[j].Progress[u.ID] >= goals[j].Target
	})
	writeJSON(w, http.StatusOK, goals)
}

func (s *Server) writeGoal(w http.ResponseWriter, r *http.Request, u *User, id string, status int) {
	goals, err := s.loadGoals(r.Context(), u, id, false)
	if err != nil {
		fail(w, err)
		return
	}
	if len(goals) == 0 {
		fail(w, notFound())
		return
	}
	writeJSON(w, status, goals[0])
}

func (s *Server) getGoal(w http.ResponseWriter, r *http.Request, u *User) {
	if err := s.requirePro(r.Context(), u, "goals"); err != nil {
		fail(w, err)
		return
	}
	s.writeGoal(w, r, u, r.PathValue("id"), http.StatusOK)
}

type goalInput struct {
	Title    *string `json:"title"`
	Icon     *string `json:"icon"`
	Cadence  *string `json:"cadence"`
	Target   *int    `json:"target"`
	Archived *bool   `json:"archived"`
}

func (in *goalInput) apply(g *Goal) error {
	var err error
	if in.Title != nil {
		if g.Title, err = clean(*in.Title, 80, "عنوان هدف", true); err != nil {
			return err
		}
	}
	if in.Icon != nil {
		if g.Icon, err = clean(*in.Icon, 30, "آیکون", false); err != nil {
			return err
		}
	}
	if in.Cadence != nil {
		if !oneOf(*in.Cadence, "daily", "weekly") {
			return badRequest("تکرار نامعتبر است")
		}
		g.Cadence = *in.Cadence
	}
	if in.Target != nil {
		g.Target = clamp(*in.Target, 1, 7)
	}
	if g.Cadence == "daily" {
		g.Target = 1
	}
	if in.Archived != nil {
		g.Archived = *in.Archived
	}
	if g.Title == "" {
		return badRequest("عنوان هدف را بنویس")
	}
	return nil
}

func (s *Server) createGoal(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	if err := s.requirePro(ctx, u, "goals"); err != nil {
		fail(w, err)
		return
	}
	var in goalInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	g := Goal{ID: newID(), Icon: "plant", Cadence: "weekly", Target: 1}
	if err := in.apply(&g); err != nil {
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO goals(id, couple_id, created_by, title, icon, cadence, target) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		g.ID, u.CoupleID, u.ID, g.Title, g.Icon, g.Cadence, g.Target); err != nil {
		fail(w, err)
		return
	}
	s.writeGoal(w, r, u, g.ID, http.StatusCreated)
}

func (s *Server) updateGoal(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	if err := s.requirePro(ctx, u, "goals"); err != nil {
		fail(w, err)
		return
	}
	var in goalInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	goals, err := s.loadGoals(ctx, u, r.PathValue("id"), false)
	if err != nil || len(goals) == 0 {
		fail(w, notFound())
		return
	}
	g := goals[0]
	if err := in.apply(&g); err != nil {
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(ctx, `UPDATE goals SET title=$1, icon=$2, cadence=$3, target=$4, archived=$5 WHERE id=$6`,
		g.Title, g.Icon, g.Cadence, g.Target, g.Archived, g.ID); err != nil {
		fail(w, err)
		return
	}
	s.writeGoal(w, r, u, g.ID, http.StatusOK)
}

func (s *Server) deleteGoal(w http.ResponseWriter, r *http.Request, u *User) {
	if _, err := s.db.Exec(r.Context(), `DELETE FROM goals WHERE id=$1 AND couple_id=$2`, r.PathValue("id"), u.CoupleID); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// checkinGoal records (or updates) the user's check-in for a day, today by default.
func (s *Server) checkinGoal(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	if err := s.requirePro(ctx, u, "goals"); err != nil {
		fail(w, err)
		return
	}
	var in struct {
		Day     string `json:"day"`
		Note    string `json:"note"`
		Rating  int    `json:"rating"`
		PhotoID string `json:"photo_id"`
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
	note, err := clean(in.Note, 500, "یادداشت", false)
	if err != nil {
		fail(w, err)
		return
	}
	if !s.ownsUpload(r, u, in.PhotoID) {
		fail(w, badRequest("عکس نامعتبر است"))
		return
	}
	id := r.PathValue("id")
	tag, err := s.db.Exec(ctx, `INSERT INTO goal_checkins(id, goal_id, user_id, day, note, rating, photo_id)
		SELECT $1, id, $3, $4, $5, $6, $7 FROM goals WHERE id=$2 AND couple_id=$8
		ON CONFLICT (goal_id, user_id, day) DO UPDATE SET note=EXCLUDED.note, rating=EXCLUDED.rating, photo_id=EXCLUDED.photo_id`,
		newID(), id, u.ID, d, note, clamp(in.Rating, 0, 5), in.PhotoID, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, notFound())
		return
	}
	s.writeGoal(w, r, u, id, http.StatusOK)
}

func (s *Server) deleteCheckin(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	if _, err := s.db.Exec(r.Context(), `DELETE FROM goal_checkins c USING goals g
		WHERE c.goal_id=g.id AND g.id=$1 AND g.couple_id=$2 AND c.id=$3 AND c.user_id=$4`, id, u.CoupleID, r.PathValue("cid"), u.ID); err != nil {
		fail(w, err)
		return
	}
	s.writeGoal(w, r, u, id, http.StatusOK)
}
