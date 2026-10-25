// Package api implements the Everpair HTTP JSON API.
package api

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	UploadDir    string
	CookieSecure bool
	BillingMode  string // "mock" completes checkout instantly without charging
}

type Server struct {
	db      *pgxpool.Pool
	cfg     Config
	limiter *rateLimiter
}

func New(pool *pgxpool.Pool, cfg Config) *Server {
	return &Server{db: pool, cfg: cfg, limiter: newRateLimiter(10, 10*time.Minute)}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	a := s.auth

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/auth/signup", s.signup)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)

	mux.Handle("GET /api/me", a(s.getMe))
	mux.Handle("PATCH /api/me", a(s.updateMe))
	mux.Handle("DELETE /api/me", a(s.deleteMe))
	mux.Handle("GET /api/me/export", a(s.exportMe))
	mux.Handle("PATCH /api/couple", a(s.updateCouple))
	mux.Handle("POST /api/couple/join", a(s.joinCouple))
	mux.Handle("POST /api/couple/leave", a(s.leaveCouple))
	mux.Handle("POST /api/couple/invite", a(s.regenerateInvite))

	mux.Handle("POST /api/uploads", a(s.upload))
	mux.Handle("GET /api/files/{id}", a(s.serveFile))

	mux.Handle("GET /api/interests", a(s.listInterests))
	mux.Handle("POST /api/interests", a(s.createInterest))
	mux.Handle("PATCH /api/interests/{id}", a(s.updateInterest))
	mux.Handle("DELETE /api/interests/{id}", a(s.deleteInterest))
	mux.Handle("POST /api/interests/{id}/gifted", a(s.toggleGifted))

	mux.Handle("GET /api/occasions", a(s.listOccasions))
	mux.Handle("POST /api/occasions", a(s.createOccasion))
	mux.Handle("PATCH /api/occasions/{id}", a(s.updateOccasion))
	mux.Handle("DELETE /api/occasions/{id}", a(s.deleteOccasion))

	mux.Handle("GET /api/plans", a(s.listPlans))
	mux.Handle("POST /api/plans", a(s.createPlan))
	mux.Handle("PATCH /api/plans/{id}", a(s.updatePlan))
	mux.Handle("DELETE /api/plans/{id}", a(s.deletePlan))

	mux.Handle("GET /api/memories", a(s.listMemories))
	mux.Handle("POST /api/memories", a(s.createMemory))
	mux.Handle("GET /api/memories/{id}", a(s.getMemory))
	mux.Handle("PATCH /api/memories/{id}", a(s.updateMemory))
	mux.Handle("DELETE /api/memories/{id}", a(s.deleteMemory))
	mux.Handle("PUT /api/memories/{id}/reaction", a(s.reactMemory))
	mux.Handle("POST /api/memories/{id}/photos", a(s.addMemoryPhotos))
	mux.Handle("DELETE /api/memories/{id}/photos/{upload}", a(s.removeMemoryPhoto))

	mux.Handle("GET /api/ideas", a(s.listIdeas))
	mux.Handle("POST /api/ideas/{id}/feedback", a(s.ideaFeedback))
	mux.Handle("GET /api/suggest/ideas", a(s.suggestIdeas))
	mux.Handle("GET /api/suggest/today", a(s.suggestToday))
	mux.Handle("GET /api/suggest/surprise", a(s.suggestSurprise))

	mux.Handle("GET /api/moods", a(s.listMoods))
	mux.Handle("PUT /api/moods/today", a(s.saveTodayMood))
	mux.Handle("GET /api/assistant/today", a(s.assistantToday))
	mux.Handle("POST /api/assistant/feedback", a(s.assistantFeedback))
	mux.Handle("GET /api/history", a(s.history))

	mux.Handle("GET /api/cycle", a(s.getCycle))
	mux.Handle("PUT /api/cycle/settings", a(s.saveCycleSettings))
	mux.Handle("POST /api/cycle/start", a(s.startPeriod))
	mux.Handle("POST /api/cycle/end", a(s.endPeriod))
	mux.Handle("PUT /api/cycle/today", a(s.saveCycleDay))
	mux.Handle("DELETE /api/cycle/periods/{id}", a(s.deletePeriod))

	mux.Handle("GET /api/goals", a(s.listGoals))
	mux.Handle("POST /api/goals", a(s.createGoal))
	mux.Handle("GET /api/goals/{id}", a(s.getGoal))
	mux.Handle("PATCH /api/goals/{id}", a(s.updateGoal))
	mux.Handle("DELETE /api/goals/{id}", a(s.deleteGoal))
	mux.Handle("POST /api/goals/{id}/checkins", a(s.checkinGoal))
	mux.Handle("DELETE /api/goals/{id}/checkins/{cid}", a(s.deleteCheckin))

	mux.Handle("GET /api/billing", a(s.billing))
	mux.Handle("POST /api/billing/checkout", a(s.checkout))
	mux.Handle("POST /api/billing/cancel", a(s.cancelRenewal))

	mux.Handle("GET /api/questions/categories", a(s.questionCategories))
	mux.Handle("GET /api/questions/next", a(s.nextQuestion))
	mux.Handle("GET /api/questions/favorites", a(s.favoriteQuestions))
	mux.Handle("POST /api/questions/{id}/log", a(s.logQuestion))

	mux.Handle("GET /api/games/state", a(s.gameState))
	mux.Handle("GET /api/games/question", a(s.gameQuestion))
	mux.Handle("POST /api/games/rounds", a(s.createRound))
	mux.Handle("POST /api/games/rounds/{id}/guess", a(s.guessRound))
	mux.Handle("GET /api/rewards", a(s.listRewards))
	mux.Handle("POST /api/rewards", a(s.createReward))
	mux.Handle("DELETE /api/rewards/{id}", a(s.deleteReward))

	return recoverer(csrfGuard(mux))
}

// ---- middleware ----

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic", "err", v, "path", r.URL.Path)
				writeErr(w, http.StatusInternalServerError, "خطای غیرمنتظره رخ داد")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// csrfGuard requires a custom header on state-changing requests. Browsers cannot send
// it cross-site without a CORS preflight, which this API never approves.
func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Everpair") != "1" {
			writeErr(w, http.StatusForbidden, "درخواست نامعتبر")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- helpers ----

type apiError struct {
	status int
	msg    string
	code   string
}

func (e *apiError) Error() string { return e.msg }

func badRequest(msg string) error { return &apiError{status: http.StatusBadRequest, msg: msg} }
func notFound() error             { return &apiError{status: http.StatusNotFound, msg: "پیدا نشد"} }
func forbidden(msg string) error  { return &apiError{status: http.StatusForbidden, msg: msg} }

// proRequired tells the client to show the upgrade sheet; feature names the locked feature.
func proRequired(feature string) error {
	return &apiError{status: http.StatusPaymentRequired, msg: "این بخش مخصوص Everpair پرو است", code: "pro_required:" + feature}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail maps an error to a response; unknown errors are logged and hidden.
func fail(w http.ResponseWriter, err error) {
	var ae *apiError
	switch {
	case errors.As(err, &ae) && ae.code != "":
		writeJSON(w, ae.status, map[string]string{"error": ae.msg, "code": ae.code})
	case errors.As(err, &ae):
		writeErr(w, ae.status, ae.msg)
	case errors.Is(err, pgx.ErrNoRows):
		writeErr(w, http.StatusNotFound, "پیدا نشد")
	default:
		slog.Error("request failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "خطای سرور، دوباره تلاش کنید")
	}
}

func readJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return badRequest("داده ارسالی نامعتبر است")
	}
	return nil
}

const idAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"

func newID() string { return randString(16, idAlphabet) }

func randString(n int, alphabet string) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

// clean trims a user string and enforces a max length in characters.
func clean(s string, max int, field string, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if required && s == "" {
		return "", badRequest(field + " را وارد کنید")
	}
	if utf8.RuneCountInString(s) > max {
		return "", badRequest(fmt.Sprintf("%s حداکثر %s کاراکتر است", field, fa(max)))
	}
	return s, nil
}

func cleanLink(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "https://" + s
	}
	if len(s) > 1000 || strings.ContainsAny(s, " \n\t<>\"") {
		return "", badRequest("لینک نامعتبر است")
	}
	return s, nil
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Date is a calendar date serialized as "YYYY-MM-DD"; the empty string means NULL.
type Date string

func (d *Date) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*d = ""
	case time.Time:
		*d = Date(v.Format("2006-01-02"))
	case string:
		*d = Date(v)
	default:
		return fmt.Errorf("cannot scan %T into Date", src)
	}
	return nil
}

func (d Date) Value() (driver.Value, error) {
	if d == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", string(d))
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (d Date) valid() bool {
	if d == "" {
		return true
	}
	t, err := time.Parse("2006-01-02", string(d))
	return err == nil && t.Year() > 1900 && t.Year() < 2200
}

func parseDate(s string, field string, required bool) (Date, error) {
	d := Date(strings.TrimSpace(s))
	if required && d == "" {
		return "", badRequest(field + " را انتخاب کنید")
	}
	if !d.valid() {
		return "", badRequest(field + " نامعتبر است")
	}
	return d, nil
}
