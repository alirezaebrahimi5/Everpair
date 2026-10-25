package api

import (
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---- deep conversation questions ----

func (s *Server) questionCategories(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT question_id FROM question_log WHERE couple_id=$1 AND status<>'skipped'`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	seen, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		fail(w, err)
		return
	}
	seenSet := map[string]bool{}
	for _, id := range seen {
		seenSet[id] = true
	}
	type cat struct {
		QuestionCategory
		Total     int  `json:"total"`
		Discussed int  `json:"discussed"`
		Locked    bool `json:"locked"`
	}
	pro := s.isPro(r.Context(), u)
	out := make([]cat, 0, len(questionCategories))
	for _, c := range questionCategories {
		item := cat{QuestionCategory: c, Locked: !pro && c.Depth > 1}
		for _, q := range questions {
			if q.Category == c.Key {
				item.Total++
				if seenSet[q.ID] {
					item.Discussed++
				}
			}
		}
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// nextQuestion picks a random question the couple has not discussed yet,
// falling back to the full pool once a category is exhausted.
func (s *Server) nextQuestion(w http.ResponseWriter, r *http.Request, u *User) {
	cat := r.URL.Query().Get("cat")
	exclude := r.URL.Query().Get("exclude")
	// Free plan gets the light categories; deeper ones are Pro.
	free := map[string]bool{}
	for _, c := range questionCategories {
		free[c.Key] = c.Depth == 1
	}
	pro := s.isPro(r.Context(), u)
	if cat != "" && !free[cat] && !pro {
		fail(w, proRequired("questions"))
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT question_id FROM question_log WHERE couple_id=$1`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	logged, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		fail(w, err)
		return
	}
	used := map[string]bool{exclude: true}
	for _, id := range logged {
		used[id] = true
	}
	var fresh, pool []Question
	for _, q := range questions {
		if (cat != "" && q.Category != cat) || (!pro && !free[q.Category]) {
			continue
		}
		if q.ID != exclude {
			pool = append(pool, q)
		}
		if !used[q.ID] {
			fresh = append(fresh, q)
		}
	}
	if len(fresh) == 0 {
		fresh = pool
	}
	if len(fresh) == 0 {
		fail(w, notFound())
		return
	}
	writeJSON(w, http.StatusOK, fresh[rand.IntN(len(fresh))])
}

func (s *Server) logQuestion(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Status string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if !oneOf(in.Status, "discussed", "skipped", "fav", "clear") {
		fail(w, badRequest("وضعیت نامعتبر"))
		return
	}
	var err error
	if in.Status == "clear" {
		_, err = s.db.Exec(r.Context(), `DELETE FROM question_log WHERE couple_id=$1 AND question_id=$2`, u.CoupleID, r.PathValue("id"))
	} else {
		_, err = s.db.Exec(r.Context(), `INSERT INTO question_log(couple_id, question_id, status) VALUES ($1,$2,$3)
			ON CONFLICT (couple_id, question_id) DO UPDATE SET status=EXCLUDED.status`, u.CoupleID, r.PathValue("id"), in.Status)
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) favoriteQuestions(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT question_id FROM question_log WHERE couple_id=$1 AND status='fav' ORDER BY created_at DESC`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		fail(w, err)
		return
	}
	byID := map[string]Question{}
	for _, q := range questions {
		byID[q.ID] = q
	}
	out := []Question{}
	for _, id := range ids {
		if q, ok := byID[id]; ok {
			out = append(out, q)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// ---- "How well do you know me?" ----

type Round struct {
	ID         string         `json:"id"`
	Question   KnowMeQuestion `json:"question"`
	AnswererID string         `json:"answerer_id"`
	GuesserID  string         `json:"guesser_id"`
	Answer     *int           `json:"answer"`
	Guess      *int           `json:"guess"`
	Correct    *bool          `json:"correct"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (s *Server) gameState(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT id, question_id, answerer_id, guesser_id, answer, guess, created_at
		FROM guess_rounds WHERE couple_id=$1 ORDER BY created_at DESC LIMIT 200`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	defer rows.Close()
	scores := map[string]int{}
	toGuess, waiting, recent := []Round{}, []Round{}, []Round{}
	for rows.Next() {
		var rd Round
		var qid string
		var answer int
		var guess *int
		if err := rows.Scan(&rd.ID, &qid, &rd.AnswererID, &rd.GuesserID, &answer, &guess, &rd.CreatedAt); err != nil {
			fail(w, err)
			return
		}
		rd.Question = knowMeByID[qid]
		rd.Guess = guess
		switch {
		case guess == nil && rd.GuesserID == u.ID:
			toGuess = append(toGuess, rd) // the answer stays hidden until guessed
		case guess == nil:
			rd.Answer = &answer
			waiting = append(waiting, rd)
		default:
			rd.Answer = &answer
			ok := *guess == answer
			rd.Correct = &ok
			if ok {
				scores[rd.GuesserID]++
			}
			if len(recent) < 10 {
				recent = append(recent, rd)
			}
		}
	}
	if err := rows.Err(); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"scores": scores, "to_guess": toGuess, "waiting": waiting, "recent": recent})
}

func (s *Server) gameQuestion(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT question_id FROM guess_rounds WHERE couple_id=$1 AND answerer_id=$2`, u.CoupleID, u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	asked, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		fail(w, err)
		return
	}
	used := map[string]bool{r.URL.Query().Get("exclude"): true}
	for _, id := range asked {
		used[id] = true
	}
	var fresh []KnowMeQuestion
	for _, q := range knowMeQuestions {
		if !used[q.ID] {
			fresh = append(fresh, q)
		}
	}
	if len(fresh) == 0 {
		fresh = knowMeQuestions
	}
	writeJSON(w, http.StatusOK, fresh[rand.IntN(len(fresh))])
}

func (s *Server) createRound(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		QuestionID string `json:"question_id"`
		Answer     int    `json:"answer"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	q, ok := knowMeByID[in.QuestionID]
	if !ok || in.Answer < 0 || in.Answer >= len(q.Options) {
		fail(w, badRequest("پاسخ نامعتبر است"))
		return
	}
	p, err := s.partnerOf(r.Context(), u)
	if err != nil {
		fail(w, err)
		return
	}
	if p == nil {
		fail(w, badRequest("برای این بازی، اول پارتنرتان را دعوت کنید"))
		return
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO guess_rounds(id, couple_id, question_id, answerer_id, guesser_id, answer)
		VALUES ($1,$2,$3,$4,$5,$6)`, newID(), u.CoupleID, q.ID, u.ID, p.ID, in.Answer); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Server) guessRound(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Guess int }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	var answer int
	err := s.db.QueryRow(r.Context(), `UPDATE guess_rounds SET guess=$1, guessed_at=now()
		WHERE id=$2 AND couple_id=$3 AND guesser_id=$4 AND guess IS NULL RETURNING answer`,
		clamp(in.Guess, 0, 3), r.PathValue("id"), u.CoupleID, u.ID).Scan(&answer)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"answer": answer, "correct": answer == in.Guess})
}

// ---- rewards the couple agrees on for game winners ----

type Reward struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedBy string `json:"created_by"`
}

func (s *Server) listRewards(w http.ResponseWriter, r *http.Request, u *User) {
	rows, err := s.db.Query(r.Context(), `SELECT id, title, created_by FROM rewards WHERE couple_id=$1 ORDER BY created_at`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Reward, error) {
		var rw Reward
		err := row.Scan(&rw.ID, &rw.Title, &rw.CreatedBy)
		return rw, err
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createReward(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Title string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	title, err := clean(in.Title, 80, "عنوان جایزه", true)
	if err != nil {
		fail(w, err)
		return
	}
	rw := Reward{ID: newID(), Title: title, CreatedBy: u.ID}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO rewards(id, couple_id, created_by, title) VALUES ($1,$2,$3,$4)`,
		rw.ID, u.CoupleID, u.ID, rw.Title); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rw)
}

func (s *Server) deleteReward(w http.ResponseWriter, r *http.Request, u *User) {
	if _, err := s.db.Exec(r.Context(), `DELETE FROM rewards WHERE id=$1 AND couple_id=$2`, r.PathValue("id"), u.CoupleID); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
