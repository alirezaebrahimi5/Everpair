package api

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// Free plan keeps up to this many photos per memory; Pro allows up to 30.
const freePhotosPerMemory = 3

type Reaction struct {
	UserID string `json:"user_id"`
	Rating int    `json:"rating"`
	Again  int    `json:"again"`
	Note   string `json:"note"`
}

type Memory struct {
	ID         string     `json:"id"`
	CreatedBy  string     `json:"created_by"`
	Title      string     `json:"title"`
	HappenedOn Date       `json:"happened_on"`
	Place      string     `json:"place"`
	Cost       int64      `json:"cost"`
	Kind       string     `json:"kind"`
	IdeaID     string     `json:"idea_id"`
	Story      string     `json:"story"`
	Cover      string     `json:"cover"`
	PhotoCount int        `json:"photo_count"`
	Photos     []string   `json:"photos,omitempty"`
	Reactions  []Reaction `json:"reactions"`
	CreatedAt  time.Time  `json:"created_at"`
}

const memoryCols = `m.id, m.created_by, m.title, m.happened_on, m.place, m.cost, m.kind, m.idea_id, m.story, m.created_at,
	COALESCE((SELECT upload_id FROM memory_photos p WHERE p.memory_id=m.id ORDER BY position LIMIT 1), ''),
	(SELECT count(*) FROM memory_photos p WHERE p.memory_id=m.id),
	COALESCE((SELECT json_agg(json_build_object('user_id', x.user_id, 'rating', x.rating, 'again', x.again, 'note', x.note))
		FROM memory_reactions x WHERE x.memory_id=m.id), '[]'::json)`

func scanMemory(row pgx.Row) (Memory, error) {
	var m Memory
	err := row.Scan(&m.ID, &m.CreatedBy, &m.Title, &m.HappenedOn, &m.Place, &m.Cost, &m.Kind, &m.IdeaID, &m.Story,
		&m.CreatedAt, &m.Cover, &m.PhotoCount, &m.Reactions)
	return m, err
}

func (s *Server) listMemories(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT `+memoryCols+` FROM memories m WHERE m.couple_id=$1
		ORDER BY m.happened_on DESC, m.created_at DESC`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Memory, error) { return scanMemory(row) })
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) loadMemory(ctx context.Context, u *User, id string) (Memory, error) {
	m, err := scanMemory(s.db.QueryRow(ctx, `SELECT `+memoryCols+` FROM memories m WHERE m.id=$1 AND m.couple_id=$2`, id, u.CoupleID))
	if err != nil {
		return m, err
	}
	rows, err := s.db.Query(ctx, `SELECT upload_id FROM memory_photos WHERE memory_id=$1 ORDER BY position`, id)
	if err != nil {
		return m, err
	}
	m.Photos, err = pgx.CollectRows(rows, pgx.RowTo[string])
	return m, err
}

func (s *Server) getMemory(w http.ResponseWriter, r *http.Request, u *User) {
	m, err := s.loadMemory(r.Context(), u, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

type memoryInput struct {
	Title      *string  `json:"title"`
	HappenedOn *string  `json:"happened_on"`
	Place      *string  `json:"place"`
	Cost       *int64   `json:"cost"`
	Kind       *string  `json:"kind"`
	IdeaID     *string  `json:"idea_id"`
	Story      *string  `json:"story"`
	PhotoIDs   []string `json:"photo_ids"`
	PlanID     string   `json:"plan_id"`
}

func (in *memoryInput) apply(m *Memory) error {
	var err error
	if in.Title != nil {
		if m.Title, err = clean(*in.Title, 120, "عنوان", true); err != nil {
			return err
		}
	}
	if in.HappenedOn != nil {
		if m.HappenedOn, err = parseDate(*in.HappenedOn, "تاریخ", true); err != nil {
			return err
		}
	}
	if in.Place != nil {
		if m.Place, err = clean(*in.Place, 120, "مکان", false); err != nil {
			return err
		}
	}
	if in.Cost != nil {
		if *in.Cost < 0 || *in.Cost > 1e13 {
			return badRequest("هزینه نامعتبر است")
		}
		m.Cost = *in.Cost
	}
	if in.IdeaID != nil {
		m.IdeaID = *in.IdeaID
		if idea, ok := ideaByID[m.IdeaID]; ok && in.Kind == nil {
			m.Kind = idea.Kind
		}
	}
	if in.Kind != nil {
		if m.Kind, err = clean(*in.Kind, 20, "نوع", false); err != nil {
			return err
		}
	}
	if in.Story != nil {
		if m.Story, err = clean(*in.Story, 5000, "متن خاطره", false); err != nil {
			return err
		}
	}
	if m.Title == "" || m.HappenedOn == "" {
		return badRequest("عنوان و تاریخ خاطره لازم است")
	}
	return nil
}

func (s *Server) attachPhotos(ctx context.Context, tx pgx.Tx, u *User, memoryID string, ids []string) error {
	if len(ids) > 30 {
		return badRequest("حداکثر ۳۰ عکس برای هر خاطره")
	}
	var start, count int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(max(position)+1, 0), count(*) FROM memory_photos WHERE memory_id=$1`, memoryID).Scan(&start, &count); err != nil {
		return err
	}
	if count+len(ids) > freePhotosPerMemory && !s.isPro(ctx, u) {
		return proRequired("photos")
	}
	for i, id := range ids {
		tag, err := tx.Exec(ctx, `INSERT INTO memory_photos(memory_id, upload_id, position)
			SELECT $1, id, $3 FROM uploads WHERE id=$2 AND couple_id=$4 ON CONFLICT DO NOTHING`,
			memoryID, id, start+i, u.CoupleID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return badRequest("یکی از عکس‌ها نامعتبر است")
		}
	}
	return nil
}

func (s *Server) createMemory(w http.ResponseWriter, r *http.Request, u *User) {
	var in memoryInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	m := Memory{ID: newID(), CreatedBy: u.ID}
	if err := in.apply(&m); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	if err := s.checkLimit(ctx, u, "memories"); err != nil {
		fail(w, err)
		return
	}
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO memories(id, couple_id, created_by, title, happened_on, place, cost, kind, idea_id, story)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			m.ID, u.CoupleID, u.ID, m.Title, m.HappenedOn, m.Place, m.Cost, m.Kind, m.IdeaID, m.Story)
		if err != nil {
			return err
		}
		if in.PlanID != "" {
			if _, err := tx.Exec(ctx, `UPDATE plans SET status='done' WHERE id=$1 AND couple_id=$2`, in.PlanID, u.CoupleID); err != nil {
				return err
			}
		}
		return s.attachPhotos(ctx, tx, u, m.ID, in.PhotoIDs)
	})
	if err != nil {
		fail(w, err)
		return
	}
	m, err = s.loadMemory(ctx, u, m.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// updateMemory lets both partners edit a shared memory.
func (s *Server) updateMemory(w http.ResponseWriter, r *http.Request, u *User) {
	var in memoryInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	m, err := s.loadMemory(ctx, u, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if err := in.apply(&m); err != nil {
		fail(w, err)
		return
	}
	_, err = s.db.Exec(ctx, `UPDATE memories SET title=$1, happened_on=$2, place=$3, cost=$4, kind=$5, idea_id=$6, story=$7
		WHERE id=$8`, m.Title, m.HappenedOn, m.Place, m.Cost, m.Kind, m.IdeaID, m.Story, m.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) deleteMemory(w http.ResponseWriter, r *http.Request, u *User) {
	tag, err := s.db.Exec(r.Context(), `DELETE FROM memories WHERE id=$1 AND couple_id=$2 AND created_by=$3`,
		r.PathValue("id"), u.CoupleID, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, forbidden("فقط ثبت‌کننده می‌تواند این خاطره را حذف کند"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) reactMemory(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Rating int    `json:"rating"`
		Again  int    `json:"again"`
		Note   string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	note, err := clean(in.Note, 1000, "یادداشت", false)
	if err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	id := r.PathValue("id")
	tag, err := s.db.Exec(ctx, `INSERT INTO memory_reactions(memory_id, user_id, rating, again, note)
		SELECT id, $3, $4, $5, $6 FROM memories WHERE id=$1 AND couple_id=$2
		ON CONFLICT (memory_id, user_id) DO UPDATE SET rating=EXCLUDED.rating, again=EXCLUDED.again,
			note=EXCLUDED.note, updated_at=now()`,
		id, u.CoupleID, u.ID, clamp(in.Rating, 1, 5), clamp(in.Again, -1, 1), note)
	if err != nil {
		fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, notFound())
		return
	}
	m, err := s.loadMemory(ctx, u, id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) addMemoryPhotos(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		PhotoIDs []string `json:"photo_ids"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	id := r.PathValue("id")
	if _, err := s.loadMemory(ctx, u, id); err != nil {
		fail(w, err)
		return
	}
	if err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.attachPhotos(ctx, tx, u, id, in.PhotoIDs) }); err != nil {
		fail(w, err)
		return
	}
	m, err := s.loadMemory(ctx, u, id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) removeMemoryPhoto(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	id := r.PathValue("id")
	_, err := s.db.Exec(ctx, `DELETE FROM memory_photos p USING memories m
		WHERE p.memory_id=m.id AND m.id=$1 AND m.couple_id=$2 AND p.upload_id=$3`, id, u.CoupleID, r.PathValue("upload"))
	if err != nil {
		fail(w, err)
		return
	}
	m, err := s.loadMemory(ctx, u, id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
