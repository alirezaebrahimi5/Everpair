package api

import (
	"context"
	"fmt"
	"hash/fnv"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// The daily assistant turns what the couple has shared (moods, occasions, plans, memories,
// interests) into a short, explainable brief. It is rule-based on purpose: every card says
// why it was chosen, and it never infers more than the data supports.

type CardAction struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type MessageOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type Card struct {
	Type    string          `json:"type"`
	Key     string          `json:"key"`
	Icon    string          `json:"icon"`
	Tone    string          `json:"tone"`
	Title   string          `json:"title"`
	Text    string          `json:"text"`
	Reason  string          `json:"reason,omitempty"`
	Options []MessageOption `json:"options,omitempty"`
	Action  *CardAction     `json:"action,omitempty"`
	Data    any             `json:"data,omitempty"`
	Locked  bool            `json:"locked,omitempty"`
	prio    int
}

type upcomingEvent struct {
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Date       Date   `json:"date"`
	Days       int    `json:"days"`
	Years      int    `json:"years"`
	ForPartner bool   `json:"for_partner"`
}

// brief holds everything the rules look at for one user on one day.
type brief struct {
	u, p           *User
	today          time.Time
	seed           string
	myToday        *Mood
	partnerToday   *Mood
	myRecent       []Mood
	events         []upcomingEvent
	plansToday     []Plan
	daysSinceDate  int // -1 when there is no date yet
	recentMemory   *Memory
	throwback      *Memory
	usedKeys       map[string]bool
	togetherDays   int // -1 when the anniversary is unknown
	askedQuestions map[string]bool
	myCycle        *CycleStatus
	myComforts     []string
	partnerCycle   *sharedCycle // only when she chose to share
}

// partnerSensitive reports whether the partner is in her period or PMS days.
func (b *brief) partnerSensitive() string {
	if pc := b.partnerCycle; pc != nil && (pc.Status.Phase == "period" || pc.Status.Phase == "pms") {
		return pc.Status.Phase
	}
	return ""
}

func comfortList(keys []string, n int) (words []string, icon string) {
	if len(keys) == 0 {
		keys = defaultComforts
	}
	for _, k := range keys {
		if len(words) == n {
			break
		}
		w, ok := comfortWords[k]
		if !ok {
			w = k // her own item, as she wrote it
		}
		words = append(words, w)
		if icon == "" {
			icon = comfortIcons[k]
		}
	}
	if icon == "" {
		icon = "heart"
	}
	return words, icon
}

func hashScore(seed, key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(seed + key))
	return h.Sum32()
}

// shuffled returns indexes 0..n-1 in a stable order for the seed.
func shuffled(n int, seed string) []int {
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return hashScore(seed, fmt.Sprint(idx[a])) < hashScore(seed, fmt.Sprint(idx[b])) })
	return idx
}

func (s *Server) buildBrief(ctx context.Context, u *User) (*brief, error) {
	b := &brief{u: u, today: today(), daysSinceDate: -1, togetherDays: -1, usedKeys: map[string]bool{}, askedQuestions: map[string]bool{}}
	b.seed = u.ID + b.today.Format("2006-01-02")
	var err error
	if b.p, err = s.partnerOf(ctx, u); err != nil {
		return nil, err
	}

	mine, theirs, err := s.moodsSince(ctx, u, b.today.AddDate(0, 0, -6))
	if err != nil {
		return nil, err
	}
	b.myRecent = mine
	td := todayDate()
	if len(mine) > 0 && mine[0].Day == td {
		b.myToday = &mine[0]
	}
	if len(theirs) > 0 && theirs[0].Day == td {
		b.partnerToday = &theirs[0]
	}

	// Occasions: stored ones the user may see, plus birthdays and the anniversary.
	var anniversary Date
	if err := s.db.QueryRow(ctx, `SELECT anniversary FROM couples WHERE id=$1`, u.CoupleID).Scan(&anniversary); err != nil {
		return nil, err
	}
	type raw struct {
		title, kind string
		date        Date
		yearly, fp  bool
	}
	var occ []raw
	rows, err := s.db.Query(ctx, `SELECT title, kind, date, yearly FROM occasions WHERE couple_id=$1 AND (created_by=$2 OR NOT secret)`, u.CoupleID, u.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var o raw
		if err := rows.Scan(&o.title, &o.kind, &o.date, &o.yearly); err != nil {
			return nil, err
		}
		occ = append(occ, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if anniversary != "" {
		occ = append(occ, raw{"سالگرد آشنایی‌تان", "anniversary", anniversary, true, true})
		if a, err := time.Parse("2006-01-02", string(anniversary)); err == nil {
			b.togetherDays = daysBetween(a, b.today)
		}
	}
	if b.p != nil && b.p.Birthday != "" {
		occ = append(occ, raw{"تولد " + b.p.Name, "birthday", b.p.Birthday, true, true})
	}
	for _, o := range occ {
		d, err := time.Parse("2006-01-02", string(o.date))
		if err != nil {
			continue
		}
		next, years := nextOccurrence(d, o.yearly)
		if days := daysBetween(b.today, next); days >= 0 && days <= 14 {
			b.events = append(b.events, upcomingEvent{o.title, o.kind, Date(next.Format("2006-01-02")), days, years, o.fp})
		}
	}
	sort.Slice(b.events, func(i, j int) bool { return b.events[i].Days < b.events[j].Days })

	rows, err = s.db.Query(ctx, `SELECT `+planCols+` FROM plans WHERE couple_id=$1 AND status='planned' AND scheduled_on = $2`, u.CoupleID, b.today)
	if err != nil {
		return nil, err
	}
	if b.plansToday, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Plan, error) { return scanPlan(r) }); err != nil {
		return nil, err
	}

	rows, err = s.db.Query(ctx, `SELECT `+memoryCols+` FROM memories m WHERE m.couple_id=$1 ORDER BY m.happened_on DESC LIMIT 60`, u.CoupleID)
	if err != nil {
		return nil, err
	}
	memories, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Memory, error) { return scanMemory(r) })
	if err != nil {
		return nil, err
	}
	var old []Memory
	for i := range memories {
		m := &memories[i]
		d, _ := time.Parse("2006-01-02", string(m.HappenedOn))
		ago := daysBetween(d, b.today)
		if i == 0 {
			b.daysSinceDate = ago
		}
		if avgRating(m) >= 4 {
			if ago <= 3 && b.recentMemory == nil {
				b.recentMemory = m
			} else if ago >= 21 {
				old = append(old, *m)
			}
		}
	}
	if len(old) > 0 {
		pick := old[hashScore(b.seed, "throwback")%uint32(len(old))]
		b.throwback = &pick
	}

	if cs, logs, err := s.loadCycle(ctx, u.ID); err != nil {
		return nil, err
	} else if cs != nil && cs.Enabled {
		st := predictCycle(*cs, logs, b.today)
		b.myCycle, b.myComforts = &st, cs.Comforts
	}
	if b.partnerCycle, err = s.partnerCycle(ctx, b.p); err != nil {
		return nil, err
	}

	rows, err = s.db.Query(ctx, `SELECT item_key FROM assistant_log WHERE user_id=$1 AND action='used' AND created_at > now() - interval '30 days'`, u.ID)
	if err != nil {
		return nil, err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		b.usedKeys[k] = true
	}
	rows, err = s.db.Query(ctx, `SELECT question_id FROM question_log WHERE couple_id=$1`, u.CoupleID)
	if err != nil {
		return nil, err
	}
	asked, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, q := range asked {
		b.askedQuestions[q] = true
	}
	return b, nil
}

func avgRating(m *Memory) float64 {
	if len(m.Reactions) == 0 {
		return 0
	}
	sum := 0
	for _, r := range m.Reactions {
		sum += r.Rating
	}
	return float64(sum) / float64(len(m.Reactions))
}

// messageContexts lists the situations that fit today, most specific first, each with a reason.
func (b *brief) messageContexts() [][2]string {
	var out [][2]string
	name := b.p.Name
	for _, e := range b.events {
		if e.Days == 0 && (e.ForPartner || e.Kind == "anniversary") {
			out = append(out, [2]string{e.Kind, "امروز " + e.Title + " است"})
		} else if e.Days == 0 && e.Kind == "holiday" {
			out = append(out, [2]string{"holiday", "امروز " + e.Title + " است"})
		}
	}
	switch b.partnerSensitive() {
	case "period":
		out = append(out, [2]string{"partner_period", name + " این روزها پریود است"})
	case "pms":
		out = append(out, [2]string{"partner_pms", name + " احتمالاً در روزهای PMS است"})
	}
	if mc := b.myCycle; mc != nil && (mc.Phase == "period" || mc.Phase == "pms") {
		out = append(out, [2]string{"me_" + mc.Phase, map[string]string{"period": "روزهای پریود توست", "pms": "احتمالاً روزهای PMS توست"}[mc.Phase] + "؛ گفتنش به " + name + " کمک می‌کند"})
	}
	if pm := b.partnerToday; pm != nil {
		switch {
		case pm.Mood <= 2:
			out = append(out, [2]string{"partner_low", name + " امروز " + moodWords[pm.Mood]})
		case pm.Stress == 3:
			out = append(out, [2]string{"partner_stressed", name + " امروز استرس زیادی دارد"})
		case pm.Energy == 1:
			out = append(out, [2]string{"partner_tired", name + " امروز خسته است"})
		case pm.Mood >= 4:
			out = append(out, [2]string{"partner_happy", name + " امروز " + moodWords[pm.Mood]})
		}
		for _, t := range pm.Tags {
			if t == "work" && (pm.Stress >= 2 || pm.Mood <= 3) {
				out = append(out, [2]string{"partner_work", "امروز کار " + name + " را درگیر کرده"})
				break
			}
		}
	}
	if len(b.plansToday) > 0 {
		out = append(out, [2]string{"plan_today", "امروز برنامه دونفره دارید"})
	}
	if b.recentMemory != nil {
		out = append(out, [2]string{"after_date", "«" + b.recentMemory.Title + "» را تازه ثبت کرده‌اید"})
	}
	if b.myToday != nil && b.myToday.Mood <= 2 {
		out = append(out, [2]string{"me_low", "خودت امروز حال خوبی نداری؛ گفتنش کمک می‌کند"})
	}
	for _, e := range b.events {
		if e.Days > 0 && e.Days <= 7 && e.ForPartner {
			out = append(out, [2]string{"occasion_soon", e.Title + " نزدیک است"})
			break
		}
	}
	if b.daysSinceDate >= 14 {
		out = append(out, [2]string{"miss_dates", fmt.Sprintf("%d روز از آخرین دیت ثبت‌شده گذشته", b.daysSinceDate)})
	}
	switch h := now().Hour(); {
	case h >= 5 && h < 11:
		out = append(out, [2]string{"morning", "صبح است"})
	case h >= 21 || h < 2:
		out = append(out, [2]string{"night", "آخر شب است"})
	}
	return append(out, [2]string{"love", "یک جمله ساده هم کافی است"})
}

func (b *brief) fill(cat, text string) string {
	text = strings.ReplaceAll(text, "{p}", b.p.Name)
	if b.recentMemory != nil {
		text = strings.ReplaceAll(text, "{m}", b.recentMemory.Title)
	}
	// Occasion messages use the occasion's own day count; others use days since the last date.
	for _, e := range b.events {
		if (cat == "holiday" && e.Days == 0) || (cat == "occasion_soon" && e.Days > 0 && e.ForPartner) {
			text = strings.ReplaceAll(strings.ReplaceAll(text, "{o}", e.Title), "{d}", fa(e.Days))
			break
		}
	}
	return strings.ReplaceAll(text, "{d}", fa(b.daysSinceDate))
}

// messageCard offers three sentences: two for the most specific situation, one general.
func (b *brief) messageCard() Card {
	ctxs := b.messageContexts()
	var opts []MessageOption
	seen := map[string]bool{}
	add := func(cat string, n int) {
		list := assistantMessages[cat]
		for _, i := range shuffled(len(list), b.seed+cat) {
			key := fmt.Sprintf("msg:%s:%d", cat, i)
			if n == 0 {
				return
			}
			if b.usedKeys[key] || seen[key] {
				continue
			}
			seen[key] = true
			opts = append(opts, MessageOption{Key: key, Text: b.fill(cat, list[i])})
			n--
		}
	}
	add(ctxs[0][0], 2)
	if len(ctxs) > 1 {
		add(ctxs[1][0], 1)
	}
	add("love", 3-len(opts))
	return Card{Type: "message", Key: "message", Icon: "chat-teardrop-text", Tone: "rose",
		Title: "جمله امروز برای " + b.p.Name, Reason: ctxs[0][1], Options: opts, prio: 85}
}

func faDigits(s string) string {
	return strings.NewReplacer("0", "۰", "1", "۱", "2", "۲", "3", "۳", "4", "۴", "5", "۵", "6", "۶", "7", "۷", "8", "۸", "9", "۹").Replace(s)
}

func fa(n int) string { return faDigits(fmt.Sprint(n)) }

// assistantToday returns today's brief: check-in prompt, partner mood, a sentence to say,
// events, a gift, a date, a small gesture, a question, a throwback and a tip.
func (s *Server) assistantToday(w http.ResponseWriter, r *http.Request, u *User) {
	ctx := r.Context()
	b, err := s.buildBrief(ctx, u)
	if err != nil {
		fail(w, err)
		return
	}
	var cards []Card

	if b.myToday == nil {
		cards = append(cards, Card{Type: "checkin", Key: "checkin", Icon: "smiley", Tone: "butter", prio: 100,
			Title: "امروز حالت چطور است؟", Text: "با یک لمس ثبتش کن تا پیشنهادهای امروز دقیق‌تر شوند."})
	}

	if b.p == nil {
		cards = append(cards, Card{Type: "tip", Key: "invite", Icon: "users", Tone: "rose", prio: 90,
			Title: "دستیار با دو نفر کامل می‌شود", Text: "پارتنرت را دعوت کن تا جمله‌های روزانه، ایده هدیه و پیشنهاد دیت بر اساس حال هر دو نفر ساخته شوند.",
			Action: &CardAction{"دعوت پارتنر", "/settings"}})
	} else {
		if pm := b.partnerToday; pm != nil {
			text := b.p.Name + " امروز " + moodWords[pm.Mood]
			var parts []string
			if pm.Energy == 1 {
				parts = append(parts, "خسته است")
			}
			if pm.Stress == 3 {
				parts = append(parts, "استرس زیادی دارد")
			}
			if len(parts) > 0 {
				text += " و " + strings.Join(parts, " و ")
			}
			text += "."
			if len(pm.Tags) > 0 {
				var tw []string
				for _, t := range pm.Tags {
					tw = append(tw, moodTagWords[t])
				}
				text += " درگیر: " + strings.Join(tw, "، ") + "."
			}
			tip := "روز خوبی است برای یک برنامه کوچک با هم."
			switch {
			case pm.Mood <= 2:
				tip = "امروز بیشتر گوش بده تا راه‌حل بدهی، و برنامه سنگین نگذار."
			case pm.Stress == 3 || pm.Energy == 1:
				tip = "یک کار از کارهایش را به عهده بگیر و شب را آرام نگه دار."
			}
			card := Card{Type: "partner_mood", Key: "partner_mood", Icon: moodIcon(pm.Mood), Tone: "sky", prio: 92,
				Title: "حال امروز " + b.p.Name, Text: text, Reason: tip}
			if pm.Note != "" {
				card.Data = map[string]string{"note": pm.Note}
			}
			cards = append(cards, card)
		}

		cards = append(cards, b.messageCard())

		for i, e := range b.events {
			if i == 2 {
				break
			}
			title := e.Title
			if e.Years > 0 && e.Kind == "birthday" {
				title += fmt.Sprintf(" (%s سالگی)", fa(e.Years))
			} else if e.Years > 0 && e.Kind == "anniversary" {
				title += fmt.Sprintf(" (%s سال)", fa(e.Years))
			}
			when := "امروز"
			if e.Days == 1 {
				when = "فردا"
			} else if e.Days > 1 {
				when = fa(e.Days) + " روز دیگر"
			}
			c := Card{Type: "event", Key: "event:" + e.Title, Icon: occasionIcon(e.Kind), Tone: "peach", prio: 70 + (14-e.Days)*2,
				Title: when + ": " + title, Text: occasionPrep(e.Days), Data: e}
			if e.ForPartner || e.Kind == "anniversary" {
				c.Action = &CardAction{"ایده سورپرایز", "/surprise"}
			}
			cards = append(cards, c)
		}

		for _, pl := range b.plansToday {
			if pl.Secret && pl.CreatedBy != u.ID {
				cards = append(cards, Card{Type: "event", Key: "plan:" + pl.ID, Icon: "gift", Tone: "rose", prio: 88,
					Title: b.p.Name + " امروز برایت سورپرایزی دارد", Text: "جزئیاتش را نمی‌گوییم؛ فقط امروز را برایش خالی نگه دار."})
				continue
			}
			cards = append(cards, Card{Type: "event", Key: "plan:" + pl.ID, Icon: "calendar-heart", Tone: "mint", prio: 87,
				Title: "امروز: " + pl.Title, Text: "بعد از برنامه، با یک عکس ثبتش کن تا در خاطرات بماند.",
				Action: &CardAction{"دیدن برنامه", "/plan?tab=plans"}})
		}

		// Partner's cycle, only when she shares it: care suggestions and heads-ups.
		if pc := b.partnerCycle; pc != nil {
			st := pc.Status
			words, icon := comfortList(pc.Comforts, 3)
			switch st.Phase {
			case "period", "pms":
				title := "روزهای PMS " + b.p.Name
				text := "ممکن است حساس‌تر یا خسته‌تر باشد. صبورتر باش و یک خوراکی موردعلاقه‌اش حالش را بهتر می‌کند: " + strings.Join(words, "، ") + "."
				if st.Phase == "period" {
					title = fmt.Sprintf("روز %s پریود %s", fa(st.PeriodDay), b.p.Name)
					text = "امروز برایش بگیر: " + strings.Join(words, "، ") + ". برنامه سبک بگذار و کارهای خانه را تو انجام بده."
				}
				cards = append(cards, Card{Type: "care", Key: "care:" + st.Phase, Icon: icon, Tone: "rose", prio: 91,
					Title: title, Text: text, Reason: "طبق تقویمی که " + b.p.Name + " با تو به اشتراک گذاشته",
					Data: map[string]any{"comforts": pc.Comforts}})
			case "normal":
				if st.DaysToPMS >= 1 && st.DaysToPMS <= 2 {
					cards = append(cards, Card{Type: "event", Key: "cycle:pms-soon", Icon: icon, Tone: "rose", prio: 78,
						Title: fmt.Sprintf("روزهای PMS %s احتمالاً %s روز دیگر شروع می‌شود", b.p.Name, fa(st.DaysToPMS)),
						Text:  "از قبل خوراکی‌های موردعلاقه‌اش را بگیر: " + strings.Join(words, "، ") + "."})
				}
			}
			if st.Phase == "pms" && st.DaysToNext >= 0 && st.DaysToNext <= 3 {
				when := "امروز"
				if st.DaysToNext > 0 {
					when = fa(st.DaysToNext) + " روز دیگر"
				}
				cards = append(cards, Card{Type: "event", Key: "cycle:period-soon", Icon: "calendar-dots", Tone: "rose", prio: 77,
					Title: "پریود " + b.p.Name + " احتمالاً " + when, Text: "برنامه‌های این چند روز را سبک‌تر بچین."})
			}
		}

		if b.togetherDays > 0 {
			for _, step := range []int{100, 365} {
				left := (step - b.togetherDays%step) % step
				if left > 3 {
					continue
				}
				when := "امروز"
				if left > 0 {
					when = fa(left) + " روز دیگر"
				}
				n := b.togetherDays + left
				cards = append(cards, Card{Type: "event", Key: fmt.Sprintf("milestone:%d", n), Icon: "confetti", Tone: "butter", prio: 75,
					Title: when + " " + fa(n) + "مین روز با هم بودنتان است", Text: "بهانه خوبی برای یک جشن کوچک دونفره."})
				break
			}
		}

		if items, err := s.rankSurpriseItems(r, u, b.p, 0); err == nil && len(items) > 0 {
			best := items[0]
			// On a hard day, a comforting small gift beats the highest-priority wish.
			if pm := b.partnerToday; (pm != nil && pm.Mood <= 2) || b.partnerSensitive() != "" {
				for _, it := range items {
					if oneOf(it.Category, "flower", "food", "cafe") {
						best = it
						best.Reasons = append([]string{"برای حال امروزش"}, best.Reasons...)
						break
					}
				}
			}
			cards = append(cards, Card{Type: "gift", Key: "gift:" + best.ID, Icon: "gift", Tone: "rose", prio: 60,
				Title: "ایده هدیه: " + best.Title, Text: strings.Join(best.Reasons, "، "), Data: best,
				Action: &CardAction{"دستیار سورپرایز", "/surprise"}})
		}
	}

	sg, err := s.loadSignals(ctx, u)
	if err != nil {
		fail(w, err)
		return
	}
	energy, reason := 0, ""
	for _, m := range []*Mood{b.myToday, b.partnerToday} {
		if m != nil && (energy == 0 || m.Energy < energy) {
			energy = m.Energy
		}
	}
	f := filters{budget: -1, energy: energy}
	switch energy {
	case 1:
		f.setting, reason = "home", "انرژی امروز کم است؛ یک برنامه آرام در خانه"
	case 3:
		reason = "انرژی‌تان بالاست؛ وقت یک برنامه فعال"
	}
	if ph := b.partnerSensitive(); ph != "" {
		f.energy, f.setting = 1, "home"
		reason = map[string]string{"period": "روزهای پریود ", "pms": "روزهای PMS "}[ph] + b.p.Name + "؛ یک برنامه آرام در خانه"
	} else if mc := b.myCycle; mc != nil && mc.Phase == "period" {
		f.energy, f.setting, reason = 1, "home", "روزهای پریود توست؛ یک برنامه آرام در خانه"
	}
	if dates := sg.rank(f, b.seed); len(dates) > 0 {
		d := dates[0]
		title := "پیشنهاد دیت: " + d.Title
		if b.daysSinceDate >= 14 {
			title = "وقت یک دیت است: " + d.Title
			if reason == "" {
				reason = fa(b.daysSinceDate) + " روز از آخرین دیت ثبت‌شده گذشته"
			}
		}
		if reason == "" && len(d.Reasons) > 0 {
			reason = d.Reasons[0]
		}
		cards = append(cards, Card{Type: "date", Key: "date:" + d.ID, Icon: d.Icon, Tone: "lilac", prio: 55,
			Title: title, Text: d.Desc, Reason: reason, Data: d})
	}

	if b.p != nil {
		gestures := sg.rank(filters{budget: -1, gestures: true, partner: 1}, b.seed)
		if pm := b.partnerToday; (pm != nil && pm.Mood <= 3) || b.partnerSensitive() != "" {
			comfort := map[string]bool{"love-note": true, "breakfast-bed": true, "single-flower": true, "fav-snack": true, "chore-swap": true}
			sort.SliceStable(gestures, func(i, j int) bool { return comfort[gestures[i].ID] && !comfort[gestures[j].ID] })
		}
		if len(gestures) > 0 {
			g := gestures[0]
			cards = append(cards, Card{Type: "gesture", Key: "gesture:" + g.ID, Icon: g.Icon, Tone: "peach", prio: 50,
				Title: "یک کار کوچک: " + g.Title, Text: g.Desc})
		}

		cat := "us"
		switch {
		case energy == 1:
			cat = "fun"
		case b.myToday != nil && b.myToday.Mood >= 4 && b.partnerToday != nil && b.partnerToday.Mood >= 4:
			cat = "dreams"
		default:
			cats := []string{"us", "childhood", "future", "values", "fun"}
			cat = cats[hashScore(b.seed, "qcat")%uint32(len(cats))]
		}
		var pool []Question
		for _, q := range questions {
			if q.Category == cat && !b.askedQuestions[q.ID] {
				pool = append(pool, q)
			}
		}
		if len(pool) > 0 {
			q := pool[hashScore(b.seed, "q")%uint32(len(pool))]
			cards = append(cards, Card{Type: "question", Key: "question:" + q.ID, Icon: "chats-circle", Tone: "sky", prio: 40,
				Title: "سؤال امشب", Text: q.Text, Action: &CardAction{"سؤال‌های بیشتر", "/play/questions"}})
		}
	}

	if m := b.throwback; m != nil {
		d, _ := time.Parse("2006-01-02", string(m.HappenedOn))
		cards = append(cards, Card{Type: "throwback", Key: "throwback:" + m.ID, Icon: "clock-counter-clockwise", Tone: "mint", prio: 35,
			Title: "یادتان هست؟ " + m.Title, Text: fa(daysBetween(d, b.today)) + " روز پیش. " + m.Story, Data: m,
			Action: &CardAction{"دیدن خاطره", "/memories/" + m.ID}})
	}

	cards = append(cards, b.myCycleCards()...)

	// Growth goals (Pro): one gentle nudge for a goal that still needs a check-in.
	if s.isPro(ctx, u) {
		goals, err := s.loadGoals(ctx, u, "", false)
		if err != nil {
			fail(w, err)
			return
		}
		daysLeft := 7 - daysBetween(weekStart(b.today), b.today)
		for _, g := range goals {
			done := g.Progress[u.ID]
			if done >= g.Target || (g.Cadence == "weekly" && daysLeft > 3) {
				continue
			}
			text := "امروز هنوز ثبت نشده؛ یک قدم کوچک هم حساب است."
			title := "امروز: " + g.Title
			if g.Cadence == "weekly" {
				title = "این هفته: " + g.Title
				text = fmt.Sprintf("%s از %s بار انجام شده و %s روز تا پایان هفته مانده. اگر نشد هم اشکالی ندارد.", fa(done), fa(g.Target), fa(daysLeft))
			}
			if b.p != nil && g.Progress[b.p.ID] > done {
				text += " " + b.p.Name + " این هفته جلوتر است؛ با هم انجامش دهید."
			}
			cards = append(cards, Card{Type: "goal", Key: "goal:" + g.ID, Icon: g.Icon, Tone: "mint", prio: 52,
				Title: title, Text: text, Action: &CardAction{"باهم رشد کنیم", "/goals/" + g.ID}})
			break
		}
	}
	cards = append(cards, b.tipCard())

	// Free plan: the check-in, partner mood, one sentence, events and a tip. The rest is Pro.
	if !s.isPro(ctx, u) {
		kept, locked := cards[:0], 0
		for _, c := range cards {
			switch c.Type {
			case "gift", "date", "gesture", "throwback":
				locked++
				continue
			case "message":
				if len(c.Options) > 1 {
					c.Options, c.Locked = c.Options[:1], true
				}
			}
			kept = append(kept, c)
		}
		cards = kept
		if locked > 0 {
			cards = append(cards, Card{Type: "locked", Key: "locked", Icon: "crown-simple", Tone: "butter", prio: 58,
				Title: fa(locked) + " پیشنهاد دیگر برای امروز",
				Text:  "ایده هدیه، دیتی که با حال هر دو نفر جور است، یک کار کوچک و مرور خاطره‌ها، با Everpair پرو."})
		}
	}

	sort.SliceStable(cards, func(i, j int) bool { return cards[i].prio > cards[j].prio })
	writeJSON(w, http.StatusOK, map[string]any{
		"date": todayDate(), "my_mood": b.myToday, "partner_mood": b.partnerToday, "cards": cards,
	})
}

func (b *brief) tipCard() Card {
	lowDays := 0
	for _, m := range b.myRecent {
		if m.Mood <= 2 {
			lowDays++
		}
	}
	switch {
	case lowDays >= 3:
		return Card{Type: "tip", Key: "tip:self-care", Icon: "hand-heart", Tone: "lilac", prio: 80,
			Title: "این روزها کمی سخت گذشته",
			Text:  "چند روز اخیر حالت خوب نبوده. با پارتنرت یا یک دوست حرف بزن، و اگر ادامه داشت، صحبت با یک مشاور هم می‌تواند کمک کند. این بخش فقط برای ثبت حال است، نه تشخیص."}
	case b.myToday != nil && b.partnerToday != nil && b.myToday.Stress >= 2 && b.partnerToday.Stress >= 2:
		return Card{Type: "tip", Key: "tip:both-stressed", Icon: "lightbulb", Tone: "butter", prio: 30,
			Title: "امروز هر دو تحت فشارید", Text: "شب را سبک بگیرید: شام ساده، یک قدم زدن کوتاه، و قرار نگذارید درباره مسائل سنگین تصمیم بگیرید."}
	case b.p != nil && b.partnerToday == nil:
		return Card{Type: "tip", Key: "tip:ask", Icon: "lightbulb", Tone: "butter", prio: 30,
			Title: "از حالش بپرس", Text: b.p.Name + " امروز حالش را ثبت نکرده یا به اشتراک نگذاشته. یک «امروزت چطور بود؟» واقعی، با حوصله، از هر پیشنهادی بهتر است."}
	}
	i := hashScore(b.seed, "tip") % uint32(len(assistantTips))
	return Card{Type: "tip", Key: fmt.Sprintf("tip:%d", i), Icon: "lightbulb", Tone: "butter", prio: 30,
		Title: "نکته امروز", Text: assistantTips[i]}
}

func moodIcon(m int) string {
	return [...]string{"smiley-meh", "smiley-sad", "smiley-nervous", "smiley-meh", "smiley", "smiley-wink"}[clamp(m, 0, 5)]
}

func occasionIcon(kind string) string {
	switch kind {
	case "birthday":
		return "cake"
	case "anniversary":
		return "heart"
	case "holiday":
		return "confetti"
	}
	return "push-pin"
}

func (s *Server) assistantFeedback(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		Key    string `json:"key"`
		Action string `json:"action"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, err)
		return
	}
	if !oneOf(in.Action, "used", "hide") || in.Key == "" || len(in.Key) > 120 {
		fail(w, badRequest("داده نامعتبر"))
		return
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO assistant_log(user_id, item_key, action) VALUES ($1,$2,$3)
		ON CONFLICT (user_id, item_key, action) DO UPDATE SET created_at=now()`, u.ID, in.Key, in.Action); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// myCycleCards are the user's own heads-ups: PMS or period coming, period day, late, or ended.
func (b *brief) myCycleCards() []Card {
	mc := b.myCycle
	if mc == nil || mc.Phase == "unknown" {
		return nil
	}
	action := &CardAction{"تقویم چرخه", "/cycle"}
	words, icon := comfortList(b.myComforts, 2)
	treat := "خودت را تحویل بگیر: " + strings.Join(words, " یا ") + "."
	var out []Card
	switch mc.Phase {
	case "period":
		c := Card{Type: "cycle", Key: "cycle:me-period", Icon: icon, Tone: "rose", prio: 94, Action: action,
			Title: fmt.Sprintf("روز %s پریود", fa(mc.PeriodDay)), Text: "استراحت کافی و آب گرم یادت نرود. " + treat}
		if mc.AskEnd {
			c.Title += "؛ تمام شد؟"
			c.Text = "معمولاً " + fa(mc.PeriodLen) + " روز طول می‌کشد. اگر تمام شده ثبتش کن تا پیش‌بینی بعدی دقیق‌تر شود."
		}
		out = append(out, c)
	case "pms":
		out = append(out, Card{Type: "cycle", Key: "cycle:me-pms", Icon: icon, Tone: "rose", prio: 93, Action: action,
			Title: "احتمالاً روزهای PMS", Text: fmt.Sprintf("پریود احتمالاً %s روز دیگر شروع می‌شود. ", fa(mc.DaysToNext)) + treat})
	case "late":
		out = append(out, Card{Type: "cycle", Key: "cycle:me-late", Icon: "calendar-dots", Tone: "butter", prio: 93, Action: action,
			Title: fmt.Sprintf("پریود %s روز از زمان تخمینی گذشته", fa(mc.LateDays)),
			Text:  "اگر شروع شده، ثبتش کن. چرخه‌ها گاهی جابه‌جا می‌شوند؛ اگر نگرانی، با پزشک مشورت کن."})
	case "normal":
		if mc.DaysToPMS >= 1 && mc.DaysToPMS <= 2 {
			out = append(out, Card{Type: "cycle", Key: "cycle:me-pms-soon", Icon: icon, Tone: "rose", prio: 72, Action: action,
				Title: fmt.Sprintf("روزهای PMS احتمالاً %s روز دیگر", fa(mc.DaysToPMS)), Text: "برای این روزها برنامه سبک‌تر بچین. " + treat})
		}
	}
	if mc.Irregular && mc.Phase != "period" {
		out = append(out, Card{Type: "tip", Key: "cycle:irregular", Icon: "calendar-dots", Tone: "butter", prio: 31, Action: action,
			Title: "چرخه‌ات این اواخر جابه‌جا شده", Text: fmt.Sprintf("پیش‌بینی‌ها حدود %s روز خطا دارند. هر شروع و پایان را ثبت کن تا دقیق‌تر شوند.", fa(mc.Range))})
	}
	return out
}
