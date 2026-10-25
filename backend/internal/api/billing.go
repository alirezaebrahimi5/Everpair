package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Everpair Pro is one subscription per couple. In "mock" billing mode (the default for this
// version) checkout succeeds immediately and no money moves; a real gateway plugs in here.

type PlanOffer struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Price   int64  `json:"price"` // toman
	Months  int    `json:"months"`
	Monthly int64  `json:"monthly"` // effective monthly price, for comparison
	Badge   string `json:"badge,omitempty"`
}

var planOffers = []PlanOffer{
	{ID: "monthly", Title: "ماهانه", Price: 149_000, Months: 1, Monthly: 149_000},
	{ID: "yearly", Title: "سالانه", Price: 990_000, Months: 12, Monthly: 82_500, Badge: "۴۵٪ صرفه‌جویی"},
}

type ProStatus struct {
	Active    bool       `json:"active"`
	Until     *time.Time `json:"until"`
	Plan      string     `json:"plan"`
	AutoRenew bool       `json:"auto_renew"`
}

type Payment struct {
	ID        string    `json:"id"`
	Plan      string    `json:"plan"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	Provider  string    `json:"provider"`
	Ref       string    `json:"ref"`
	PaidBy    string    `json:"paid_by"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) isPro(ctx context.Context, u *User) bool {
	var ok bool
	s.db.QueryRow(ctx, `SELECT COALESCE(pro_until > now(), false) FROM couples WHERE id=$1`, u.CoupleID).Scan(&ok)
	return ok
}

func (s *Server) billing(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	var pro ProStatus
	if err := s.db.QueryRow(ctx, `SELECT pro_until, pro_plan, auto_renew FROM couples WHERE id=$1`, u.CoupleID).
		Scan(&pro.Until, &pro.Plan, &pro.AutoRenew); err != nil {
		fail(w, err)
		return
	}
	pro.Active = pro.Until != nil && pro.Until.After(time.Now())
	rows, err := s.db.Query(ctx, `SELECT p.id, p.plan, p.amount, p.status, p.provider, p.ref, COALESCE(u.name, ''), p.created_at
		FROM payments p LEFT JOIN users u ON u.id = p.user_id WHERE p.couple_id=$1 ORDER BY p.created_at DESC LIMIT 50`, u.CoupleID)
	if err != nil {
		fail(w, err)
		return
	}
	payments, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Payment, error) {
		var p Payment
		err := row.Scan(&p.ID, &p.Plan, &p.Amount, &p.Status, &p.Provider, &p.Ref, &p.PaidBy, &p.CreatedAt)
		return p, err
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mode": s.cfg.BillingMode, "plans": planOffers, "pro": pro, "payments": payments})
}

// checkout charges the chosen plan and extends Pro from today or from the current end date.
func (s *Server) checkout(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Plan string `json:"plan"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	var offer *PlanOffer
	for i := range planOffers {
		if planOffers[i].ID == in.Plan {
			offer = &planOffers[i]
		}
	}
	if offer == nil {
		fail(w, badRequest("طرح انتخاب‌شده نامعتبر است"))
		return
	}
	if s.cfg.BillingMode != "mock" {
		fail(w, &apiError{status: http.StatusNotImplemented, msg: "درگاه پرداخت هنوز متصل نشده است"})
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE couples SET
			pro_until = GREATEST(COALESCE(pro_until, now()), now()) + make_interval(months => $1),
			pro_plan = $2, auto_renew = true WHERE id = $3`, offer.Months, offer.ID, u.CoupleID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO payments(id, couple_id, user_id, plan, amount, status, provider, ref)
			VALUES ($1,$2,$3,$4,$5,'paid','mock',$6)`,
			newID(), u.CoupleID, u.ID, offer.ID, offer.Price, "MOCK-"+strings.ToUpper(randString(8, inviteAlpha)))
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}

// cancelRenewal stops auto-renewal; Pro stays active until the paid period ends.
func (s *Server) cancelRenewal(w http.ResponseWriter, r *http.Request, u *User) {
	if _, err := s.db.Exec(r.Context(), `UPDATE couples SET auto_renew=false WHERE id=$1`, u.CoupleID); err != nil {
		fail(w, err)
		return
	}
	s.writeMe(w, r, u.ID)
}
