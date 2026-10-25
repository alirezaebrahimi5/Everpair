package api

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type Plan struct {
	ID          string    `json:"id"`
	CreatedBy   string    `json:"created_by"`
	Title       string    `json:"title"`
	IdeaID      string    `json:"idea_id"`
	Kind        string    `json:"kind"`
	ScheduledOn Date      `json:"scheduled_on"`
	Budget      int       `json:"budget"`
	Setting     string    `json:"setting"`
	Notes       string    `json:"notes"`
	Secret      bool      `json:"secret"`
	Status      string    `json:"status"`
	Masked      bool      `json:"masked"`
	CreatedAt   time.Time `json:"created_at"`
}

const planCols = `id, created_by, title, idea_id, kind, scheduled_on, budget, setting, notes, secret, status, created_at`

func scanPlan(row pgx.Row) (Plan, error) {
	var p Plan
	err := row.Scan(&p.ID, &p.CreatedBy, &p.Title, &p.IdeaID, &p.Kind, &p.ScheduledOn, &p.Budget, &p.Setting,
		&p.Notes, &p.Secret, &p.Status, &p.CreatedAt)
	return p, err
}

// listPlans shows a partner's upcoming secret plan only as a teaser: its date, never its details.
func (s *Server) listPlans(w http.ResponseWriter, r *http.Request, u *User) {
	status := r.URL.Query().Get("status")
	if !oneOf(status, "planned", "done", "cancelled") {
		status = "planned"
	}
	rows, err := s.db.Query(r.Context(), `SELECT `+planCols+` FROM plans WHERE couple_id=$1 AND status=$2
		ORDER BY scheduled_on NULLS LAST, created_at DESC`, u.CoupleID, status)
	if err != nil {
		fail(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Plan, error) { return scanPlan(row) })
	if err != nil {
		fail(w, err)
		return
	}
	t := todayDate()
	for i := range items {
		// A partner's surprise stays masked until it is done or its day has passed.
		p := &items[i]
		if p.Secret && p.CreatedBy != u.ID && p.Status == "planned" && (p.ScheduledOn == "" || p.ScheduledOn >= t) {
			*p = Plan{ID: p.ID, CreatedBy: p.CreatedBy, ScheduledOn: p.ScheduledOn, Secret: true, Masked: true,
				Status: p.Status, Title: "یک سورپرایز در راه است", CreatedAt: p.CreatedAt}
		}
	}
	writeJSON(w, http.StatusOK, items)
}

type planInput struct {
	Title       *string `json:"title"`
	IdeaID      *string `json:"idea_id"`
	Kind        *string `json:"kind"`
	ScheduledOn *string `json:"scheduled_on"`
	Budget      *int    `json:"budget"`
	Setting     *string `json:"setting"`
	Notes       *string `json:"notes"`
	Secret      *bool   `json:"secret"`
	Status      *string `json:"status"`
}

func (in *planInput) apply(p *Plan) error {
	var err error
	if in.Title != nil {
		if p.Title, err = clean(*in.Title, 120, "عنوان", true); err != nil {
			return err
		}
	}
	if in.IdeaID != nil {
		p.IdeaID = *in.IdeaID
		if idea, ok := ideaByID[p.IdeaID]; ok && in.Kind == nil {
			p.Kind = idea.Kind
		}
	}
	if in.Kind != nil {
		if p.Kind, err = clean(*in.Kind, 20, "نوع", false); err != nil {
			return err
		}
	}
	if in.ScheduledOn != nil {
		if p.ScheduledOn, err = parseDate(*in.ScheduledOn, "تاریخ", false); err != nil {
			return err
		}
	}
	if in.Budget != nil {
		p.Budget = clamp(*in.Budget, 0, 3)
	}
	if in.Setting != nil {
		if !oneOf(*in.Setting, "home", "out") {
			return badRequest("محیط نامعتبر است")
		}
		p.Setting = *in.Setting
	}
	if in.Notes != nil {
		if p.Notes, err = clean(*in.Notes, 2000, "یادداشت", false); err != nil {
			return err
		}
	}
	if in.Secret != nil {
		p.Secret = *in.Secret
	}
	if in.Status != nil {
		if !oneOf(*in.Status, "planned", "done", "cancelled") {
			return badRequest("وضعیت نامعتبر است")
		}
		p.Status = *in.Status
	}
	if p.Title == "" {
		return badRequest("عنوان برنامه لازم است")
	}
	return nil
}

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request, u *User) {
	var in planInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := s.checkLimit(r.Context(), u, "plans"); err != nil {
		fail(w, err)
		return
	}
	p := Plan{ID: newID(), CreatedBy: u.ID, Budget: 1, Setting: "out", Status: "planned", CreatedAt: time.Now()}
	if err := in.apply(&p); err != nil {
		fail(w, err)
		return
	}
	_, err := s.db.Exec(r.Context(), `INSERT INTO plans(id, couple_id, created_by, title, idea_id, kind, scheduled_on,
		budget, setting, notes, secret, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		p.ID, u.CoupleID, u.ID, p.Title, p.IdeaID, p.Kind, p.ScheduledOn, p.Budget, p.Setting, p.Notes, p.Secret, p.Status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) editablePlan(r *http.Request, u *User) (Plan, error) {
	p, err := scanPlan(s.db.QueryRow(r.Context(), `SELECT `+planCols+` FROM plans WHERE id=$1 AND couple_id=$2`,
		r.PathValue("id"), u.CoupleID))
	if err != nil {
		return p, err
	}
	if p.Secret && p.CreatedBy != u.ID {
		return p, notFound()
	}
	return p, nil
}

func (s *Server) updatePlan(w http.ResponseWriter, r *http.Request, u *User) {
	var in planInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	p, err := s.editablePlan(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if err := in.apply(&p); err != nil {
		fail(w, err)
		return
	}
	_, err = s.db.Exec(r.Context(), `UPDATE plans SET title=$1, idea_id=$2, kind=$3, scheduled_on=$4, budget=$5,
		setting=$6, notes=$7, secret=$8, status=$9 WHERE id=$10`,
		p.Title, p.IdeaID, p.Kind, p.ScheduledOn, p.Budget, p.Setting, p.Notes, p.Secret, p.Status, p.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) deletePlan(w http.ResponseWriter, r *http.Request, u *User) {
	p, err := s.editablePlan(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM plans WHERE id=$1`, p.ID); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
