package api

import (
	"context"
	"fmt"
	"hash/fnv"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// The suggestion engine is deliberately rule-based and explainable: every score
// comes with human-readable reasons, and it only uses data the couple entered.

var categoryLabels = map[string]string{
	"gift": "هدیه", "flower": "گل", "food": "غذا و دسر", "cafe": "رستوران و کافه", "fun": "تفریح",
	"travel": "سفر", "book": "کتاب", "movie": "فیلم و سریال", "music": "موسیقی", "game": "بازی",
	"hobby": "سرگرمی و مهارت", "wish": "آرزوها", "other": "سایر",
}

type signals struct {
	partnerName string
	mine        map[string]int // interest category -> count, for me
	theirs      map[string]int // interest category -> count, for partner (as visible to me)
	recentKinds []string       // most recent first, from memories and upcoming plans
	doneIdeas   map[string]bool
	avoidIdeas  map[string]bool // someone said "not again"
	kindRating  map[string]float64
	saved       map[string]bool
	dismissedBy map[string]bool // dismissed by me
}

func (s *Server) loadSignals(ctx context.Context, u *User) (*signals, error) {
	sg := &signals{mine: map[string]int{}, theirs: map[string]int{}, doneIdeas: map[string]bool{},
		avoidIdeas: map[string]bool{}, kindRating: map[string]float64{}, saved: map[string]bool{}, dismissedBy: map[string]bool{}}

	p, err := s.partnerOf(ctx, u)
	if err != nil {
		return nil, err
	}
	if p != nil {
		sg.partnerName = p.Name
	}

	rows, err := s.db.Query(ctx, `SELECT subject_id = $2, category FROM interests
		WHERE couple_id=$1 AND (owner_id=$2 OR visibility='shared')`, u.CoupleID, u.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var mine bool
		var cat string
		if err := rows.Scan(&mine, &cat); err != nil {
			return nil, err
		}
		if mine {
			sg.mine[cat]++
		} else {
			sg.theirs[cat]++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.db.Query(ctx, `
		SELECT kind, idea_id FROM (
			SELECT kind, idea_id, happened_on AS d FROM memories WHERE couple_id=$1
			UNION ALL
			SELECT kind, idea_id, COALESCE(scheduled_on, created_at::date) FROM plans WHERE couple_id=$1 AND status='planned'
		) x ORDER BY d DESC LIMIT 8`, u.CoupleID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var kind, idea string
		if err := rows.Scan(&kind, &idea); err != nil {
			return nil, err
		}
		if kind != "" {
			sg.recentKinds = append(sg.recentKinds, kind)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.db.Query(ctx, `
		SELECT m.idea_id, m.kind, COALESCE(avg(x.rating), 0), COALESCE(min(x.again), 0)
		FROM memories m LEFT JOIN memory_reactions x ON x.memory_id = m.id
		WHERE m.couple_id=$1 GROUP BY m.id`, u.CoupleID)
	if err != nil {
		return nil, err
	}
	kindSum, kindN := map[string]float64{}, map[string]float64{}
	for rows.Next() {
		var idea, kind string
		var avg float64
		var again int
		if err := rows.Scan(&idea, &kind, &avg, &again); err != nil {
			return nil, err
		}
		if idea != "" {
			sg.doneIdeas[idea] = true
			if again < 0 {
				sg.avoidIdeas[idea] = true
			}
		}
		if kind != "" && avg > 0 {
			kindSum[kind] += avg
			kindN[kind]++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for k, v := range kindSum {
		sg.kindRating[k] = v / kindN[k]
	}

	rows, err = s.db.Query(ctx, `SELECT user_id = $2, idea_id, action FROM idea_feedback
		WHERE couple_id=$1 AND (action='save' OR (action='dismiss' AND created_at > now() - interval '45 days'))`, u.CoupleID, u.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var mine bool
		var idea, action string
		if err := rows.Scan(&mine, &idea, &action); err != nil {
			return nil, err
		}
		switch {
		case action == "save":
			sg.saved[idea] = true
		case mine:
			sg.dismissedBy[idea] = true
		}
	}
	return sg, rows.Err()
}

type Suggestion struct {
	Idea
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
	Saved   bool     `json:"saved"`
	Done    bool     `json:"done"`
}

type filters struct {
	budget   int // max budget tier, -1 = any
	setting  string
	energy   int // max energy, 0 = any
	minutes  int // max duration, 0 = any
	kind     string
	gestures bool
	partner  float64 // weight boost for the partner's interests (surprise mode)
}

func parseFilters(r *http.Request) filters {
	q := r.URL.Query()
	f := filters{budget: -1}
	if v, err := strconv.Atoi(q.Get("budget")); err == nil {
		f.budget = clamp(v, -1, 3)
	}
	if s := q.Get("setting"); oneOf(s, "home", "out") {
		f.setting = s
	}
	if v, err := strconv.Atoi(q.Get("energy")); err == nil {
		f.energy = clamp(v, 0, 3)
	}
	if v, err := strconv.Atoi(q.Get("minutes")); err == nil {
		f.minutes = v
	}
	if k := q.Get("kind"); k != "" {
		f.kind = k
	}
	f.gestures = q.Get("gestures") == "1"
	return f
}

func jitter(seed, id string) float64 {
	h := fnv.New32a()
	h.Write([]byte(seed + id))
	return float64(h.Sum32()%1000) / 1000 * 0.6
}

func (sg *signals) rank(f filters, seed string) []Suggestion {
	var out []Suggestion
	for _, idea := range ideas {
		if idea.Gesture != f.gestures || sg.avoidIdeas[idea.ID] || sg.dismissedBy[idea.ID] {
			continue
		}
		if (f.budget >= 0 && idea.Budget > f.budget) || (f.setting != "" && idea.Setting != f.setting) ||
			(f.energy > 0 && idea.Energy > f.energy) || (f.minutes > 0 && idea.Minutes > f.minutes) ||
			(f.kind != "" && idea.Kind != f.kind) {
			continue
		}
		sc := Suggestion{Idea: idea, Score: 1, Saved: sg.saved[idea.ID], Done: sg.doneIdeas[idea.ID]}

		var bestTag string
		var bestW float64
		for _, t := range idea.Tags {
			w := 0.0
			if sg.mine[t] > 0 {
				w += 0.7
			}
			if sg.theirs[t] > 0 {
				w += 0.9 + f.partner
			}
			sc.Score += w
			if w > bestW {
				bestW, bestTag = w, t
			}
		}
		if bestTag != "" {
			label := categoryLabels[bestTag]
			switch {
			case sg.mine[bestTag] > 0 && sg.theirs[bestTag] > 0:
				sc.Reasons = append(sc.Reasons, fmt.Sprintf("هر دو به «%s» علاقه دارید", label))
			case sg.theirs[bestTag] > 0 && sg.partnerName != "":
				sc.Reasons = append(sc.Reasons, fmt.Sprintf("با علاقه %s به «%s» جور است", sg.partnerName, label))
			default:
				sc.Reasons = append(sc.Reasons, fmt.Sprintf("با علاقه تو به «%s» جور است", label))
			}
		}

		// Variety: penalise kinds the couple did recently, weighted by recency.
		if !idea.Gesture {
			penalty := 0.0
			for i, k := range sg.recentKinds {
				if k == idea.Kind {
					penalty += 1.2 / float64(i+1)
				}
			}
			sc.Score -= penalty
			if penalty == 0 && len(sg.recentKinds) > 0 {
				sc.Score += 0.4
				sc.Reasons = append(sc.Reasons, "با برنامه‌های اخیرتان فرق دارد")
			}
		}
		if r, ok := sg.kindRating[idea.Kind]; ok && r >= 4 {
			sc.Score += 0.8
			sc.Reasons = append(sc.Reasons, fmt.Sprintf("از فعالیت‌های %s لذت برده‌اید", kindLabels[idea.Kind]))
		}
		if sc.Done {
			sc.Score -= 0.8
		}
		if sc.Saved {
			sc.Score += 1
			sc.Reasons = append(sc.Reasons, "در فهرست ذخیره‌شده‌هایتان است")
		}
		if f.energy == 1 && idea.Energy == 1 {
			sc.Reasons = append(sc.Reasons, "مناسب یک روز کم‌انرژی")
		}
		if idea.Budget == 0 && len(sc.Reasons) < 3 {
			sc.Reasons = append(sc.Reasons, "بدون هزینه")
		}
		sc.Score += jitter(seed, idea.ID)
		out = append(out, sc)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

func daySeed(u *User) string { return u.CoupleID + time.Now().Format("2006-01-02") }

func limitParam(r *http.Request, def, max int) int {
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
		return clamp(v, 1, max)
	}
	return def
}

func (s *Server) suggestIdeas(w http.ResponseWriter, r *http.Request, u *User) {
	sg, err := s.loadSignals(r.Context(), u)
	if err != nil {
		fail(w, err)
		return
	}
	seed := daySeed(u)
	if r.URL.Query().Get("shuffle") != "" {
		seed += r.URL.Query().Get("shuffle")
	}
	list := sg.rank(parseFilters(r), seed)
	if n := limitParam(r, 12, 60); len(list) > n {
		list = list[:n]
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) suggestToday(w http.ResponseWriter, r *http.Request, u *User) {
	sg, err := s.loadSignals(r.Context(), u)
	if err != nil {
		fail(w, err)
		return
	}
	seed := daySeed(u)
	dates := sg.rank(filters{budget: -1}, seed)
	gestures := sg.rank(filters{budget: -1, gestures: true, partner: 0.5}, seed)
	if len(dates) > 6 {
		dates = dates[:6]
	}
	if len(gestures) > 3 {
		gestures = gestures[:3]
	}
	writeJSON(w, http.StatusOK, map[string]any{"dates": dates, "gestures": gestures})
}

type surpriseItem struct {
	Interest
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons"`
}

// suggestSurprise ranks the partner's wishes (shared ones and the user's private clues)
// alongside date ideas and small gestures that fit the partner's interests.
func (s *Server) suggestSurprise(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	p, err := s.partnerOf(ctx, u)
	if err != nil {
		fail(w, err)
		return
	}
	if p == nil {
		fail(w, badRequest("برای دستیار سورپرایز، اول پارتنرتان را دعوت کنید"))
		return
	}
	budget, _ := strconv.ParseInt(r.URL.Query().Get("budget"), 10, 64)
	tier := -1
	switch {
	case budget <= 0:
	case budget <= 500_000:
		tier = 1
	case budget <= 3_000_000:
		tier = 2
	default:
		tier = 3
	}

	items, err := s.rankSurpriseItems(r, u, p, budget)
	if err != nil {
		fail(w, err)
		return
	}
	if len(items) > 6 {
		items = items[:6]
	}

	sg, err := s.loadSignals(ctx, u)
	if err != nil {
		fail(w, err)
		return
	}
	seed := daySeed(u) + "surprise"
	dates := sg.rank(filters{budget: tier, partner: 1.2}, seed)
	gestures := sg.rank(filters{budget: tier, gestures: true, partner: 1.2}, seed)
	if len(dates) > 3 {
		dates = dates[:3]
	}
	if len(gestures) > 3 {
		gestures = gestures[:3]
	}
	// Free plan sees the single best match of each kind; Pro sees the full list.
	locked := !s.isPro(ctx, u)
	if locked {
		items, dates, gestures = items[:min(1, len(items))], dates[:min(1, len(dates))], nil
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "dates": dates, "gestures": gestures, "locked": locked})
}

func (s *Server) listIdeas(w http.ResponseWriter, r *http.Request, u *User) {
	sg, err := s.loadSignals(r.Context(), u)
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]Suggestion, 0, len(ideas))
	for _, i := range ideas {
		out = append(out, Suggestion{Idea: i, Saved: sg.saved[i.ID], Done: sg.doneIdeas[i.ID]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ideas": out, "kinds": kindLabels})
}

func (s *Server) ideaFeedback(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Action string }
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	id := r.PathValue("id")
	if _, ok := ideaByID[id]; !ok {
		fail(w, notFound())
		return
	}
	var err error
	switch in.Action {
	case "save", "dismiss":
		_, err = s.db.Exec(r.Context(), `INSERT INTO idea_feedback(couple_id, user_id, idea_id, action) VALUES ($1,$2,$3,$4)
			ON CONFLICT (user_id, idea_id) DO UPDATE SET action=EXCLUDED.action, created_at=now()`, u.CoupleID, u.ID, id, in.Action)
	case "clear":
		_, err = s.db.Exec(r.Context(), `DELETE FROM idea_feedback WHERE couple_id=$1 AND idea_id=$2 AND (user_id=$3 OR action='save')`,
			u.CoupleID, id, u.ID)
	default:
		err = badRequest("عملیات نامعتبر")
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// rankSurpriseItems ranks the partner's wishes the user can see (shared items plus the
// user's own private clues), skipping anything already gifted or over budget.
func (s *Server) rankSurpriseItems(r *http.Request, u *User, p *User, budget int64) ([]surpriseItem, error) {
	all, err := s.visibleInterests(r, u, p.ID)
	if err != nil {
		return nil, err
	}
	var items []surpriseItem
	for _, it := range all {
		if it.GiftedAt != nil || (budget > 0 && it.Price > budget) {
			continue
		}
		si := surpriseItem{Interest: it, Score: float64(it.Priority) * 1.5}
		if it.OwnerID == u.ID {
			si.Score += 1
			si.Reasons = append(si.Reasons, "خودت یادداشتش کرده بودی؛ احتمالاً انتظارش را ندارد")
		} else {
			si.Reasons = append(si.Reasons, p.Name+" خودش در فهرست علایقش گذاشته")
		}
		if it.Priority == 3 {
			si.Reasons = append(si.Reasons, "اولویت بالا")
		}
		if time.Since(it.CreatedAt) < 30*24*time.Hour {
			si.Score += 1
			si.Reasons = append(si.Reasons, "به‌تازگی به آن اشاره شده")
		}
		if budget > 0 && it.Price > 0 {
			si.Reasons = append(si.Reasons, "در محدوده بودجه‌ات")
		}
		items = append(items, si)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	return items, nil
}
