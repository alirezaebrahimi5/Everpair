package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type Couple struct {
	ID          string    `json:"id"`
	InviteCode  string    `json:"invite_code"`
	Anniversary Date      `json:"anniversary"`
	Theme       string    `json:"theme"`
	CreatedAt   time.Time `json:"created_at"`
	Pro         ProStatus `json:"pro"`
}

type meResponse struct {
	User    User   `json:"user"`
	Partner *User  `json:"partner"`
	Couple  Couple `json:"couple"`
}

var themes = []string{"rose", "sage", "lavender", "sand", "night"}

// partnerOf returns the other member of the user's couple, or nil when solo.
func (s *Server) partnerOf(ctx context.Context, u *User) (*User, error) {
	var p User
	err := s.db.QueryRow(ctx, `SELECT id, name, avatar, birthday, gender FROM users WHERE couple_id=$1 AND id<>$2`,
		u.CoupleID, u.ID).Scan(&p.ID, &p.Name, &p.Avatar, &p.Birthday, &p.Gender)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Server) writeMe(w http.ResponseWriter, r *http.Request, userID string) {
	ctx := r.Context()
	var res meResponse
	u := &res.User
	err := s.db.QueryRow(ctx, `SELECT id, email, name, avatar, birthday, gender, couple_id FROM users WHERE id=$1`, userID).
		Scan(&u.ID, &u.Email, &u.Name, &u.Avatar, &u.Birthday, &u.Gender, &u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	c := &res.Couple
	err = s.db.QueryRow(ctx, `SELECT id, invite_code, anniversary, theme, created_at, pro_until, pro_plan, auto_renew
		FROM couples WHERE id=$1`, u.CoupleID).
		Scan(&c.ID, &c.InviteCode, &c.Anniversary, &c.Theme, &c.CreatedAt, &c.Pro.Until, &c.Pro.Plan, &c.Pro.AutoRenew)
	if err != nil {
		fail(w, err)
		return
	}
	c.Pro.Active = c.Pro.Until != nil && c.Pro.Until.After(time.Now())
	if res.Partner, err = s.partnerOf(ctx, u); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request, u *User) { s.writeMe(w, r, u.ID) }

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Name     *string
		Avatar   *string
		Birthday *string
		Gender   *string
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	name, avatar, birthday, gender := u.Name, u.Avatar, u.Birthday, u.Gender
	var err error
	if in.Name != nil {
		if name, err = clean(*in.Name, 40, "نام", true); err != nil {
			fail(w, err)
			return
		}
	}
	if in.Avatar != nil {
		if avatar, err = clean(*in.Avatar, 16, "آواتار", false); err != nil {
			fail(w, err)
			return
		}
	}
	if in.Birthday != nil {
		if birthday, err = parseDate(*in.Birthday, "تاریخ تولد", false); err != nil {
			fail(w, err)
			return
		}
	}
	if in.Gender != nil {
		if !oneOf(*in.Gender, "", "female", "male", "other") {
			fail(w, badRequest("جنسیت نامعتبر است"))
			return
		}
		gender = *in.Gender
	}
	if _, err := s.db.Exec(r.Context(), `UPDATE users SET name=$1, avatar=$2, birthday=$3, gender=$4 WHERE id=$5`,
		name, avatar, birthday, gender, u.ID); err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}

func (s *Server) updateCouple(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Anniversary *string
		Theme       *string
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	if in.Anniversary != nil {
		d, err := parseDate(*in.Anniversary, "تاریخ آشنایی", false)
		if err != nil {
			fail(w, err)
			return
		}
		if _, err := s.db.Exec(ctx, `UPDATE couples SET anniversary=$1 WHERE id=$2`, d, u.CoupleID); err != nil {
			fail(w, err)
			return
		}
	}
	if in.Theme != nil {
		if !oneOf(*in.Theme, themes...) {
			fail(w, badRequest("تم نامعتبر است"))
			return
		}
		if *in.Theme != "rose" && !s.isPro(ctx, u) {
			fail(w, proRequired("themes"))
			return
		}
		if _, err := s.db.Exec(ctx, `UPDATE couples SET theme=$1 WHERE id=$2`, *in.Theme, u.CoupleID); err != nil {
			fail(w, err)
			return
		}
	}
	s.writeMe(w, r, u.ID)
}

func (s *Server) regenerateInvite(w http.ResponseWriter, r *http.Request, u *User) {
	if _, err := s.db.Exec(r.Context(), `UPDATE couples SET invite_code=$1 WHERE id=$2`,
		randString(6, inviteAlpha), u.CoupleID); err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}

// coupleTables lists every table whose rows belong to a couple space.
var coupleTables = []string{"uploads", "interests", "occasions", "plans", "memories",
	"idea_feedback", "question_log", "guess_rounds", "rewards", "moods", "goals"}

// joinCouple moves a solo user, together with everything they created so far,
// into their partner's space.
func (s *Server) joinCouple(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Code string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var mine int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE couple_id=$1`, u.CoupleID).Scan(&mine); err != nil {
			return err
		}
		if mine > 1 {
			return badRequest("شما الان در یک فضای مشترک هستید")
		}
		target, err := joinableCouple(ctx, tx, code)
		if err != nil {
			return err
		}
		if target == u.CoupleID {
			return badRequest("این کد دعوت خودتان است؛ آن را برای پارتنرتان بفرستید")
		}
		for _, t := range coupleTables {
			if _, err := tx.Exec(ctx, `UPDATE `+t+` SET couple_id=$1 WHERE couple_id=$2`, target, u.CoupleID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET couple_id=$1 WHERE id=$2`, target, u.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM couples WHERE id=$1`, u.CoupleID)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}

// leaveCouple gives the user a fresh solo space and takes along what they authored.
func (s *Server) leaveCouple(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var members int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE couple_id=$1`, u.CoupleID).Scan(&members); err != nil {
			return err
		}
		if members < 2 {
			return badRequest("شما هنوز به پارتنری متصل نیستید")
		}
		fresh := newID()
		if _, err := tx.Exec(ctx, `INSERT INTO couples(id, invite_code) VALUES ($1,$2)`, fresh, randString(6, inviteAlpha)); err != nil {
			return err
		}
		moves := []string{
			`UPDATE uploads SET couple_id=$1 WHERE couple_id=$2 AND owner_id=$3`,
			`UPDATE interests SET couple_id=$1, subject_id=owner_id WHERE couple_id=$2 AND owner_id=$3 AND subject_id=$3`,
			`DELETE FROM interests WHERE couple_id=$2 AND owner_id=$3 AND $1<>''`,
			`UPDATE occasions SET couple_id=$1 WHERE couple_id=$2 AND created_by=$3`,
			`UPDATE plans SET couple_id=$1 WHERE couple_id=$2 AND created_by=$3`,
			`UPDATE memories SET couple_id=$1 WHERE couple_id=$2 AND created_by=$3`,
			`UPDATE idea_feedback SET couple_id=$1 WHERE couple_id=$2 AND user_id=$3`,
			`DELETE FROM guess_rounds WHERE couple_id=$2 AND (answerer_id=$3 OR guesser_id=$3) AND $1<>''`,
			`UPDATE rewards SET couple_id=$1 WHERE couple_id=$2 AND created_by=$3`,
			`UPDATE moods SET couple_id=$1 WHERE couple_id=$2 AND user_id=$3`,
			`UPDATE users SET couple_id=$1 WHERE id=$3 AND couple_id=$2`,
		}
		for _, q := range moves {
			if _, err := tx.Exec(ctx, q, fresh, u.CoupleID, u.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}

func (s *Server) deleteMe(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Password string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	var hash string
	if err := s.db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id=$1`, u.ID).Scan(&hash); err != nil {
		fail(w, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		fail(w, badRequest("رمز عبور اشتباه است"))
		return
	}
	rows, err := s.db.Query(ctx, `SELECT id FROM uploads WHERE owner_id=$1`, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	files, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		fail(w, err)
		return
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1`, u.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM couples c WHERE c.id=$1 AND NOT EXISTS (SELECT 1 FROM users WHERE couple_id=c.id)`, u.CoupleID)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	for _, f := range files {
		os.Remove(filepath.Join(s.cfg.UploadDir, f))
	}
	s.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// exportMe returns everything the user can see, as a portable JSON document.
func (s *Server) exportMe(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	out := map[string]any{"exported_at": time.Now(), "user": u}
	queries := map[string]string{
		"interests": `SELECT row_to_json(i) FROM interests i WHERE couple_id=$1 AND (owner_id=$2 OR visibility='shared')`,
		"occasions": `SELECT row_to_json(o) FROM occasions o WHERE couple_id=$1 AND (created_by=$2 OR NOT secret)`,
		"plans":     `SELECT row_to_json(p) FROM plans p WHERE couple_id=$1 AND (created_by=$2 OR NOT secret)`,
		"memories":  `SELECT row_to_json(m) FROM memories m WHERE couple_id=$1 AND $2<>''`,
		"reactions": `SELECT row_to_json(x) FROM memory_reactions x WHERE user_id=$2 AND $1<>''`,
		"moods":     `SELECT row_to_json(x) FROM moods x WHERE user_id=$2 AND $1<>''`,
		"periods":   `SELECT row_to_json(x) FROM periods x WHERE user_id=$2 AND $1<>''`,
		"cycle":     `SELECT row_to_json(x) FROM cycle_days x WHERE user_id=$2 AND $1<>''`,
	}
	for key, q := range queries {
		rows, err := s.db.Query(ctx, q, u.CoupleID, u.ID)
		if err != nil {
			fail(w, err)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err != nil {
			fail(w, err)
			return
		}
		out[key] = items
	}
	w.Header().Set("Content-Disposition", `attachment; filename="everpair-export.json"`)
	writeJSON(w, http.StatusOK, out)
}
