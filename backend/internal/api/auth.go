package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "ep_session"
	sessionTTL    = 60 * 24 * time.Hour
	inviteAlpha   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email,omitempty"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Birthday Date   `json:"birthday"`
	Gender   string `json:"gender"`
	CoupleID string `json:"-"`
}

type authedHandler func(w http.ResponseWriter, r *http.Request, u *User)

func (s *Server) auth(h authedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			writeErr(w, http.StatusUnauthorized, "لطفاً وارد شوید")
			return
		}
		var u User
		err = s.db.QueryRow(r.Context(), `
			SELECT u.id, u.email, u.name, u.avatar, u.birthday, u.gender, u.couple_id
			FROM sessions s JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > now()`, hashToken(c.Value),
		).Scan(&u.ID, &u.Email, &u.Name, &u.Avatar, &u.Birthday, &u.Gender, &u.CoupleID)
		if err != nil {
			s.clearCookie(w)
			writeErr(w, http.StatusUnauthorized, "نشست شما منقضی شده، دوباره وارد شوید")
			return
		}
		h(w, r, &u)
	})
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (s *Server) startSession(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	_, err := s.db.Exec(ctx, `INSERT INTO sessions(token_hash, user_id, expires_at) VALUES ($1,$2,$3)`,
		hashToken(token), userID, time.Now().Add(sessionTTL))
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: int(sessionTTL.Seconds()),
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode})
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name       string `json:"name"`
		Email      string `json:"email"`
		Password   string `json:"password"`
		InviteCode string `json:"invite_code"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	name, err := clean(in.Name, 40, "نام", true)
	if err != nil {
		fail(w, err)
		return
	}
	email := normalizeEmail(in.Email)
	if !strings.Contains(email, "@") || len(email) > 200 {
		fail(w, badRequest("ایمیل معتبر وارد کنید"))
		return
	}
	if len([]rune(in.Password)) < 8 {
		fail(w, badRequest("رمز عبور باید حداقل ۸ کاراکتر باشد"))
		return
	}
	if !s.limiter.allow("signup:" + clientIP(r)) {
		fail(w, &apiError{status: http.StatusTooManyRequests, msg: "تلاش‌ها زیاد بود، کمی بعد امتحان کنید"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}

	ctx := r.Context()
	userID := newID()
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, email).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return badRequest("این ایمیل قبلاً ثبت شده است")
		}
		coupleID := ""
		if code := strings.ToUpper(strings.TrimSpace(in.InviteCode)); code != "" {
			id, err := joinableCouple(ctx, tx, code)
			if err != nil {
				return err
			}
			coupleID = id
		} else {
			coupleID = newID()
			if _, err := tx.Exec(ctx, `INSERT INTO couples(id, invite_code) VALUES ($1,$2)`,
				coupleID, randString(6, inviteAlpha)); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO users(id,email,password_hash,name,couple_id) VALUES ($1,$2,$3,$4,$5)`,
			userID, email, string(hash), name, coupleID)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.startSession(ctx, w, userID); err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, userID)
}

// joinableCouple resolves an invite code to a couple that still has room for a partner.
func joinableCouple(ctx context.Context, tx pgx.Tx, code string) (string, error) {
	var id string
	var members int
	err := tx.QueryRow(ctx, `
		SELECT c.id, (SELECT count(*) FROM users u WHERE u.couple_id = c.id)
		FROM couples c WHERE c.invite_code = $1 FOR UPDATE`, code).Scan(&id, &members)
	if err == pgx.ErrNoRows {
		return "", badRequest("کد دعوت پیدا نشد")
	}
	if err != nil {
		return "", err
	}
	if members >= 2 {
		return "", badRequest("این فضای مشترک کامل است")
	}
	return id, nil
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	email := normalizeEmail(in.Email)
	if !s.limiter.allow("login:" + clientIP(r) + ":" + email) {
		fail(w, &apiError{status: http.StatusTooManyRequests, msg: "تلاش‌ها زیاد بود، چند دقیقه دیگر امتحان کنید"})
		return
	}
	var id, hash string
	err := s.db.QueryRow(r.Context(), `SELECT id, password_hash FROM users WHERE email=$1`, email).Scan(&id, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		fail(w, badRequest("ایمیل یا رمز عبور اشتباه است"))
		return
	}
	if err := s.startSession(r.Context(), w, id); err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, id)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash=$1`, hashToken(c.Value))
	}
	s.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func clientIP(r *http.Request) string {
	if f := r.Header.Get("X-Real-IP"); f != "" {
		return f
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// rateLimiter is a small fixed-window limiter, enough for auth endpoints on one node.
type rateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*window
}

type window struct {
	start time.Time
	n     int
}

func newRateLimiter(max int, w time.Duration) *rateLimiter {
	return &rateLimiter{max: max, window: w, hits: map[string]*window{}}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.hits) > 10000 {
		for k, v := range l.hits {
			if now.Sub(v.start) > l.window {
				delete(l.hits, k)
			}
		}
	}
	h, ok := l.hits[key]
	if !ok || now.Sub(h.start) > l.window {
		l.hits[key] = &window{start: now, n: 1}
		return true
	}
	h.n++
	return h.n <= l.max
}
