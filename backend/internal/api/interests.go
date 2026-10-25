package api

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

var interestCategories = []string{"gift", "flower", "food", "cafe", "fun", "travel", "book",
	"movie", "music", "game", "hobby", "wish", "other"}

type Interest struct {
	ID         string     `json:"id"`
	OwnerID    string     `json:"owner_id"`
	SubjectID  string     `json:"subject_id"`
	Category   string     `json:"category"`
	Title      string     `json:"title"`
	Note       string     `json:"note"`
	ImageID    string     `json:"image_id"`
	Link       string     `json:"link"`
	Priority   int        `json:"priority"`
	Price      int64      `json:"price"`
	Visibility string     `json:"visibility"`
	GiftedAt   *time.Time `json:"gifted_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

const interestCols = `i.id, i.owner_id, i.subject_id, i.category, i.title, i.note, i.image_id, i.link,
	i.priority, i.price, i.visibility, g.gifted_at, i.created_at`

func scanInterest(row pgx.Row) (Interest, error) {
	var i Interest
	err := row.Scan(&i.ID, &i.OwnerID, &i.SubjectID, &i.Category, &i.Title, &i.Note, &i.ImageID, &i.Link,
		&i.Priority, &i.Price, &i.Visibility, &i.GiftedAt, &i.CreatedAt)
	return i, err
}

// visibleInterests returns what the user may see about subjectID: everything they wrote
// themselves, plus anything the other person chose to share.
func (s *Server) visibleInterests(r *http.Request, u *User, subjectID string) ([]Interest, error) {
	rows, err := s.db.Query(r.Context(), `
		SELECT `+interestCols+`
		FROM interests i
		LEFT JOIN interest_gifts g ON g.interest_id = i.id AND g.user_id = $3
		WHERE i.couple_id = $1 AND i.subject_id = $2 AND (i.owner_id = $3 OR i.visibility = 'shared')
		ORDER BY (g.gifted_at IS NOT NULL), i.priority DESC, i.created_at DESC`,
		u.CoupleID, subjectID, u.ID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Interest, error) { return scanInterest(row) })
}

func (s *Server) listInterests(w http.ResponseWriter, r *http.Request, u *User) {
	subject := u.ID
	if r.URL.Query().Get("subject") == "partner" {
		p, err := s.partnerOf(r.Context(), u)
		if err != nil {
			fail(w, err)
			return
		}
		if p == nil {
			writeJSON(w, http.StatusOK, []Interest{})
			return
		}
		subject = p.ID
	}
	items, err := s.visibleInterests(r, u, subject)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

type interestInput struct {
	Subject    string  `json:"subject"`
	Category   *string `json:"category"`
	Title      *string `json:"title"`
	Note       *string `json:"note"`
	ImageID    *string `json:"image_id"`
	Link       *string `json:"link"`
	Priority   *int    `json:"priority"`
	Price      *int64  `json:"price"`
	Visibility *string `json:"visibility"`
}

// apply validates the input on top of an existing (or zero) interest.
func (in *interestInput) apply(s *Server, r *http.Request, u *User, it *Interest) error {
	var err error
	if in.Category != nil {
		if !oneOf(*in.Category, interestCategories...) {
			return badRequest("دسته‌بندی نامعتبر است")
		}
		it.Category = *in.Category
	}
	if in.Title != nil {
		if it.Title, err = clean(*in.Title, 120, "عنوان", true); err != nil {
			return err
		}
	}
	if in.Note != nil {
		if it.Note, err = clean(*in.Note, 1000, "توضیحات", false); err != nil {
			return err
		}
	}
	if in.Link != nil {
		if it.Link, err = cleanLink(*in.Link); err != nil {
			return err
		}
	}
	if in.ImageID != nil {
		if !s.ownsUpload(r, u, *in.ImageID) {
			return badRequest("تصویر نامعتبر است")
		}
		it.ImageID = *in.ImageID
	}
	if in.Priority != nil {
		it.Priority = clamp(*in.Priority, 1, 3)
	}
	if in.Price != nil {
		if *in.Price < 0 || *in.Price > 1e13 {
			return badRequest("قیمت نامعتبر است")
		}
		it.Price = *in.Price
	}
	if in.Visibility != nil {
		if !oneOf(*in.Visibility, "shared", "private") {
			return badRequest("سطح دسترسی نامعتبر است")
		}
		it.Visibility = *in.Visibility
	}
	// Notes about a partner are always private to their author.
	if it.SubjectID != it.OwnerID {
		it.Visibility = "private"
	}
	if it.Category == "" || it.Title == "" {
		return badRequest("عنوان و دسته‌بندی لازم است")
	}
	return nil
}

func (s *Server) createInterest(w http.ResponseWriter, r *http.Request, u *User) {
	var in interestInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if err := s.checkLimit(r.Context(), u, "interests"); err != nil {
		fail(w, err)
		return
	}
	it := Interest{ID: newID(), OwnerID: u.ID, SubjectID: u.ID, Priority: 2, Visibility: "shared", CreatedAt: time.Now()}
	if in.Subject == "partner" {
		p, err := s.partnerOf(r.Context(), u)
		if err != nil {
			fail(w, err)
			return
		}
		if p == nil {
			fail(w, badRequest("اول پارتنرتان را دعوت کنید"))
			return
		}
		it.SubjectID = p.ID
	}
	if err := in.apply(s, r, u, &it); err != nil {
		fail(w, err)
		return
	}
	_, err := s.db.Exec(r.Context(), `
		INSERT INTO interests(id, couple_id, owner_id, subject_id, category, title, note, image_id, link, priority, price, visibility)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		it.ID, u.CoupleID, it.OwnerID, it.SubjectID, it.Category, it.Title, it.Note, it.ImageID, it.Link,
		it.Priority, it.Price, it.Visibility)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, it)
}

func (s *Server) ownedInterest(r *http.Request, u *User) (Interest, error) {
	it, err := scanInterest(s.db.QueryRow(r.Context(), `
		SELECT `+interestCols+` FROM interests i
		LEFT JOIN interest_gifts g ON g.interest_id = i.id AND g.user_id = $3
		WHERE i.id=$1 AND i.couple_id=$2`, r.PathValue("id"), u.CoupleID, u.ID))
	if err != nil {
		return it, err
	}
	if it.OwnerID != u.ID {
		return it, forbidden("فقط نویسنده می‌تواند این مورد را تغییر دهد")
	}
	return it, nil
}

func (s *Server) updateInterest(w http.ResponseWriter, r *http.Request, u *User) {
	var in interestInput
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	it, err := s.ownedInterest(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if err := in.apply(s, r, u, &it); err != nil {
		fail(w, err)
		return
	}
	_, err = s.db.Exec(r.Context(), `
		UPDATE interests SET category=$1, title=$2, note=$3, image_id=$4, link=$5, priority=$6, price=$7, visibility=$8
		WHERE id=$9`, it.Category, it.Title, it.Note, it.ImageID, it.Link, it.Priority, it.Price, it.Visibility, it.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *Server) deleteInterest(w http.ResponseWriter, r *http.Request, u *User) {
	it, err := s.ownedInterest(r, u)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM interests WHERE id=$1`, it.ID); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// toggleGifted privately marks a partner's item as already gifted by the requester.
func (s *Server) toggleGifted(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	ctx := r.Context()
	var visible bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM interests WHERE id=$1 AND couple_id=$2
		AND subject_id<>$3 AND (owner_id=$3 OR visibility='shared'))`, id, u.CoupleID, u.ID).Scan(&visible); err != nil {
		fail(w, err)
		return
	}
	if !visible {
		fail(w, notFound())
		return
	}
	tag, err := s.db.Exec(ctx, `DELETE FROM interest_gifts WHERE interest_id=$1 AND user_id=$2`, id, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	gifted := false
	if tag.RowsAffected() == 0 {
		if _, err := s.db.Exec(ctx, `INSERT INTO interest_gifts(interest_id, user_id) VALUES ($1,$2)`, id, u.ID); err != nil {
			fail(w, err)
			return
		}
		gifted = true
	}
	writeJSON(w, http.StatusOK, map[string]bool{"gifted": gifted})
}
