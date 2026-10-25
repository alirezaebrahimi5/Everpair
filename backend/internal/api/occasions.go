package api

import (
	"net/http"

	"github.com/jackc/pgx/v5"
)

type Occasion struct {
	ID        string `json:"id"`
	CreatedBy string `json:"created_by"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	Date      Date   `json:"date"`
	Yearly    bool   `json:"yearly"`
	Secret    bool   `json:"secret"`
}

// Next occurrences are computed on the client, because recurring dates
// follow the Jalali calendar there.
func (s *Server) listOccasions(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `
		SELECT id, created_by, title, kind, date, yearly, secret FROM occasions
		WHERE couple_id=$1 AND (created_by=$2 OR NOT secret) ORDER BY date`, u.CoupleID, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Occasion, error) {
		var o Occasion
		err := row.Scan(&o.ID, &o.CreatedBy, &o.Title, &o.Kind, &o.Date, &o.Yearly, &o.Secret)
		return o, err
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

type occasionInput struct {
	Title  *string `json:"title"`
	Kind   *string `json:"kind"`
	Date   *string `json:"date"`
	Yearly *bool   `json:"yearly"`
	Secret *bool   `json:"secret"`
}

func (in *occasionInput) apply(o *Occasion) error {
	var err error
	if in.Title != nil {
		if o.Title, err = clean(*in.Title, 80, "عنوان", true); err != nil {
			return err
		}
	}
	if in.Kind != nil {
		if !oneOf(*in.Kind, "anniversary", "birthday", "holiday", "custom") {
			return badRequest("نوع مناسبت نامعتبر است")
		}
		o.Kind = *in.Kind
	}
	if in.Date != nil {
		if o.Date, err = parseDate(*in.Date, "تاریخ", true); err != nil {
			return err
		}
	}
	if in.Yearly != nil {
		o.Yearly = *in.Yearly
	}
	if in.Secret != nil {
		o.Secret = *in.Secret
	}
	if o.Title == "" || o.Date == "" {
		return badRequest("عنوان و تاریخ لازم است")
	}
	return nil
}

func (s *Server) createOccasion(w http.ResponseWriter, r *http.Request, u *User) {
	var in occasionInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	o := Occasion{ID: newID(), CreatedBy: u.ID, Kind: "custom", Yearly: true}
	if err := in.apply(&o); err != nil {
		fail(w, err)
		return
	}
	_, err := s.db.Exec(r.Context(), `INSERT INTO occasions(id, couple_id, created_by, title, kind, date, yearly, secret)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, o.ID, u.CoupleID, u.ID, o.Title, o.Kind, o.Date, o.Yearly, o.Secret)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (s *Server) ownedOccasion(r *http.Request, u *User) (Occasion, error) {
	var o Occasion
	err := s.db.QueryRow(r.Context(), `SELECT id, created_by, title, kind, date, yearly, secret FROM occasions
		WHERE id=$1 AND couple_id=$2 AND (created_by=$3 OR NOT secret)`, r.PathValue("id"), u.CoupleID, u.ID).
		Scan(&o.ID, &o.CreatedBy, &o.Title, &o.Kind, &o.Date, &o.Yearly, &o.Secret)
	if err != nil {
		return o, err
	}
	// Shared occasions are editable by both partners; secret ones only by their author.
	if o.Secret && o.CreatedBy != u.ID {
		return o, notFound()
	}
	return o, nil
}

func (s *Server) updateOccasion(w http.ResponseWriter, r *http.Request, u *User) {
	var in occasionInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	o, err := s.ownedOccasion(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if o.CreatedBy != u.ID {
		in.Secret = nil
	}
	if err := in.apply(&o); err != nil {
		fail(w, err)
		return
	}
	_, err = s.db.Exec(r.Context(), `UPDATE occasions SET title=$1, kind=$2, date=$3, yearly=$4, secret=$5 WHERE id=$6`,
		o.Title, o.Kind, o.Date, o.Yearly, o.Secret, o.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) deleteOccasion(w http.ResponseWriter, r *http.Request, u *User) {
	o, err := s.ownedOccasion(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM occasions WHERE id=$1`, o.ID); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
