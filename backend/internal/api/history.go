package api

import (
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// Surprise is one entry in the couple's surprise history: a secret plan once its day has
// come, or a gift the requester marked as given.
type Surprise struct {
	Kind     string `json:"kind"` // "plan" | "gift"
	Title    string `json:"title"`
	Category string `json:"category"`
	Day      Date   `json:"day"`
	FromMe   bool   `json:"from_me"`
	Status   string `json:"status"`
	ImageID  string `json:"image_id"`
}

type historyStats struct {
	Dates          int     `json:"dates"`
	DatesThisMonth int     `json:"dates_this_month"`
	DaysSinceLast  int     `json:"days_since_last"` // -1 when there is no date yet
	AvgRating      float64 `json:"avg_rating"`
	TopKind        string  `json:"top_kind"`
	SurprisesByMe  int     `json:"surprises_by_me"`
	SurprisesForMe int     `json:"surprises_for_me"`
}

// history returns past dates (memories) and surprises, newest first, with a few stats.
func (s *Server) history(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	if !s.isPro(ctx, u) {
		fail(w, proRequired("history"))
		return
	}
	rows, err := s.db.Query(ctx, `SELECT `+memoryCols+` FROM memories m WHERE m.couple_id=$1
		ORDER BY m.happened_on DESC, m.created_at DESC`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	dates, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Memory, error) { return scanMemory(row) })
	if err != nil {
		fail(w, err)
		return
	}

	t := today()
	st := historyStats{Dates: len(dates), DaysSinceLast: -1}
	kinds := map[string]int{}
	var sum, n float64
	for i, m := range dates {
		d, _ := time.Parse("2006-01-02", string(m.HappenedOn))
		if i == 0 {
			st.DaysSinceLast = daysBetween(d, t)
		}
		if daysBetween(d, t) < 30 {
			st.DatesThisMonth++
		}
		if m.Kind != "" {
			kinds[m.Kind]++
		}
		for _, r := range m.Reactions {
			sum += float64(r.Rating)
			n++
		}
	}
	if n > 0 {
		st.AvgRating = float64(int(sum/n*10)) / 10
	}
	// Only call a kind the favorite when it clearly leads.
	best, runnerUp := 0, 0
	for k, c := range kinds {
		switch {
		case c > best:
			st.TopKind, runnerUp, best = k, best, c
		case c > runnerUp:
			runnerUp = c
		}
	}
	if best < 2 || best == runnerUp {
		st.TopKind = ""
	}

	// Secret plans are revealed once done or once their day has passed.
	surprises := []Surprise{}
	rows, err = s.db.Query(ctx, `SELECT created_by, title, kind, COALESCE(scheduled_on, created_at::date), status FROM plans
		WHERE couple_id=$1 AND secret AND status <> 'cancelled' AND (status='done' OR scheduled_on < $2)`, u.CoupleID, t)
	if err != nil {
		fail(w, err)
		return
	}
	for rows.Next() {
		var by string
		var sp Surprise
		if err := rows.Scan(&by, &sp.Title, &sp.Category, &sp.Day, &sp.Status); err != nil {
			fail(w, err)
			return
		}
		sp.Kind, sp.FromMe = "plan", by == u.ID
		surprises = append(surprises, sp)
	}
	if err := rows.Err(); err != nil {
		fail(w, err)
		return
	}

	// Gifts stay private to the giver, so only the requester's own gifts are listed.
	rows, err = s.db.Query(ctx, `SELECT i.title, i.category, g.gifted_at::date, i.image_id FROM interest_gifts g
		JOIN interests i ON i.id = g.interest_id WHERE g.user_id=$1 AND i.couple_id=$2`, u.ID, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	for rows.Next() {
		sp := Surprise{Kind: "gift", FromMe: true, Status: "done"}
		if err := rows.Scan(&sp.Title, &sp.Category, &sp.Day, &sp.ImageID); err != nil {
			fail(w, err)
			return
		}
		surprises = append(surprises, sp)
	}
	if err := rows.Err(); err != nil {
		fail(w, err)
		return
	}
	sort.SliceStable(surprises, func(i, j int) bool { return surprises[i].Day > surprises[j].Day })
	for _, sp := range surprises {
		if sp.FromMe {
			st.SurprisesByMe++
		} else {
			st.SurprisesForMe++
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"stats": st, "dates": dates, "surprises": surprises})
}
