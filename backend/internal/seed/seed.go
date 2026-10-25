// Package seed fills an empty database with a demo couple so the app can be explored right away.
package seed

import (
	"context"
	"crypto/rand"
	"embed"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"everpair/internal/clock"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Demo credentials, also documented in the README.
const (
	SaraEmail = "sara@everpair.demo"
	AliEmail  = "ali@everpair.demo"
	Password  = "everpair123"
)

// CC0 / public-domain photos from Wikimedia Commons; see photos/CREDITS.md.
//
//go:embed photos/*.jpg
var photoFS embed.FS

const idAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	for i := range b {
		b[i] = idAlphabet[int(b[i])%len(idAlphabet)]
	}
	return string(b)
}

// day returns a date relative to today, so the demo always looks current.
func day(offset int) time.Time {
	return clock.Today().AddDate(0, 0, offset)
}

// Demo seeds the demo couple once. It does nothing if the demo accounts already exist.
func Demo(ctx context.Context, pool *pgxpool.Pool, uploadDir string) error {
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, SaraEmail).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var written []string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		couple, sara, ali := newID(), newID(), newID()
		exec := func(sql string, args ...any) {
			if err == nil {
				_, err = tx.Exec(ctx, sql, args...)
			}
		}
		// upload copies an embedded photo into the upload store and returns its id.
		upload := func(name, owner string) string {
			if err != nil || name == "" {
				return ""
			}
			var data []byte
			if data, err = photoFS.ReadFile("photos/" + name + ".jpg"); err != nil {
				return ""
			}
			id := newID()
			if err = os.WriteFile(filepath.Join(uploadDir, id), data, 0o644); err != nil {
				return ""
			}
			written = append(written, id)
			exec(`INSERT INTO uploads(id,couple_id,owner_id,mime,size) VALUES ($1,$2,$3,'image/jpeg',$4)`, id, couple, owner, len(data))
			return id
		}

		exec(`INSERT INTO couples(id, invite_code, anniversary, theme) VALUES ($1,'DEMO42',$2,'rose')`, couple, day(-3*365-40))
		exec(`INSERT INTO users(id,email,password_hash,name,avatar,birthday,gender,couple_id) VALUES
			($1,$2,$3,'سارا','cat',$4,'female',$5), ($6,$7,$3,'علی','dog',$8,'male',$5)`,
			sara, SaraEmail, string(hash), day(-29*365+9), couple, ali, AliEmail, day(-31*365+21))

		// Interests: each person's wishlist (shared + private) and Sara's secret clues about Ali.
		type interest struct {
			owner, subject, cat, title, note, link, vis, photo string
			prio                                               int
			price                                              int64
		}
		for _, it := range []interest{
			{sara, sara, "flower", "رز صورتی", "دسته‌گل کوچک، بدون کاغذ کادوی براق", "", "shared", "rose-bouquet", 3, 450_000},
			{sara, sara, "book", "کتاب «بلندی‌های بادگیر»", "نسخه جلد سخت با ترجمه خوب", "https://www.iranketab.ir", "shared", "old-book", 2, 380_000},
			{sara, sara, "cafe", "کافه لمیز", "می‌خواهم کیک گردویش را امتحان کنم", "", "shared", "carrot-cake", 2, 0},
			{sara, sara, "hobby", "کلاس سفالگری", "یک جلسه آزمایشی دونفره", "", "shared", "pottery", 3, 1_800_000},
			{sara, sara, "travel", "سفر به ماسوله", "پاییز، وقتی مه دارد", "", "shared", "masuleh", 2, 0},
			{sara, sara, "music", "کنسرت همایون شجریان", "", "", "shared", "concert", 1, 3_500_000},
			{sara, sara, "gift", "عطر گل یاس", "فعلاً برای خودم نگه می‌دارم", "", "private", "", 2, 2_200_000},
			{ali, ali, "book", "کتاب «ملت عشق»", "نسخه جلد سخت", "https://www.iranketab.ir", "shared", "books", 3, 350_000},
			{ali, ali, "music", "صفحه وینیل پینک فلوید", "آلبوم The Dark Side of the Moon", "", "shared", "vinyl", 2, 2_500_000},
			{ali, ali, "game", "بازی رومیزی «کاتان»", "", "", "shared", "board-game", 2, 1_200_000},
			{ali, ali, "food", "سوشی", "سالمون، بدون واسابی زیاد", "", "shared", "sushi", 3, 0},
			{ali, ali, "fun", "اتاق فرار ترسناک", "", "", "shared", "padlock", 1, 600_000},
			{ali, ali, "gift", "ساعت هوشمند", "هنوز مطمئن نیستم", "", "private", "smartwatch", 1, 9_000_000},
			{sara, ali, "flower", "آفتابگردان", "گفت آفتابگردان حالش را خوب می‌کند", "", "private", "sunflower", 2, 300_000},
			{sara, ali, "gift", "کیف پول چرمی قهوه‌ای", "کیف فعلی‌اش پاره شده؛ خودش نگفته", "", "private", "", 3, 1_500_000},
		} {
			exec(`INSERT INTO interests(id,couple_id,owner_id,subject_id,category,title,note,link,priority,price,visibility,image_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				newID(), couple, it.owner, it.subject, it.cat, it.title, it.note, it.link, it.prio, it.price, it.vis, upload(it.photo, it.owner))
		}

		exec(`INSERT INTO occasions(id,couple_id,created_by,title,kind,date,yearly,secret) VALUES
			($1,$2,$3,'روز ولنتاین ایرانی (سپندارمذگان)','holiday','2025-02-18',true,false),
			($4,$2,$3,'تولد مادر علی','birthday',$5,true,false),
			($6,$2,$7,'سالگرد اولین سفرمان','anniversary',$8,true,false)`,
			newID(), couple, sara, newID(), day(-58*365+45), newID(), ali, day(-2*365+12))

		exec(`INSERT INTO plans(id,couple_id,created_by,title,idea_id,kind,scheduled_on,budget,setting,notes,secret) VALUES
			($1,$2,$3,'شب نقاشی دونفره','paint-night','creative',$4,1,'home','بوم و رنگ اکریلیک بخریم',false),
			($5,$2,$6,'شام در رستوران ژاپنی','fancy-dinner','food',$7,3,'out','میز کنار پنجره رزرو شده',true),
			($8,$2,$3,'پیک‌نیک غروب در پارک','picnic','outdoor',$9,1,'out','',false)`,
			newID(), couple, sara, day(3), newID(), ali, day(6), newID(), day(12))

		// Memories with photos and both partners' reactions: [rating, again].
		type memory struct {
			title, place, kind, idea, story string
			daysAgo                         int
			cost                            int64
			photos                          []string
			sara, ali                       [2]int
		}
		for _, m := range []memory{
			{"قدم‌زدن در دربند", "دربند، تهران", "outdoor", "nature-hike", "باران گرفت و زیر سایبان یک چایخانه پناه گرفتیم. بهترین چای عمرمان بود.", 9, 350_000,
				[]string{"mountain-trail", "tea-house"}, [2]int{5, 1}, [2]int{4, 1}},
			{"اولین کلاس سفالگری", "کارگاه سفال گلستان", "creative", "pottery-workshop", "لیوان علی کج شد ولی گفتیم همین‌طوری قشنگ‌تر است.", 24, 1_800_000,
				[]string{"pottery", "ceramic-cups"}, [2]int{5, 1}, [2]int{5, 1}},
			{"شب فیلم خانگی", "خانه", "home", "movie-marathon", "سه فیلم میازاکی پشت سر هم، با پاپ‌کورن کاراملی.", 40, 0,
				[]string{"popcorn", "movie-night"}, [2]int{4, 0}, [2]int{3, 0}},
			{"کافه کتاب انقلاب", "خیابان انقلاب", "food", "bookstore-date", "برای هم کتاب انتخاب کردیم بدون اینکه دیگری ببیند.", 61, 420_000,
				[]string{"bookstore", "cafe-books"}, [2]int{5, 1}, [2]int{4, 0}},
		} {
			id := newID()
			exec(`INSERT INTO memories(id,couple_id,created_by,title,happened_on,place,cost,kind,idea_id,story)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
				id, couple, sara, m.title, day(-m.daysAgo), m.place, m.cost, m.kind, m.idea, m.story)
			exec(`INSERT INTO memory_reactions(memory_id,user_id,rating,again,note) VALUES ($1,$2,$3,$4,''), ($1,$5,$6,$7,'')`,
				id, sara, m.sara[0], m.sara[1], ali, m.ali[0], m.ali[1])
			for i, p := range m.photos {
				exec(`INSERT INTO memory_photos(memory_id,upload_id,position) VALUES ($1,$2,$3)`, id, upload(p, sara), i)
			}
		}

		// Two weeks of moods. Ali shares his; today he is tired and stressed about work, so the
		// assistant has something to respond to. Sara has not checked in today yet.
		for d := 1; d <= 13; d++ {
			sm := []int{4, 3, 5, 4, 2, 3, 4, 5, 4, 3, 4, 5, 4}[d-1]
			exec(`INSERT INTO moods(user_id,couple_id,day,mood,energy,stress,tags,note,shared) VALUES ($1,$2,$3,$4,$5,$6,$7,'',true)`,
				sara, couple, day(-d), sm, 1+sm%3, (6-sm)%4, []string{[]string{"work", "friends", "sleep", "family"}[d%4]})
		}
		for d := 0; d <= 13; d++ {
			am := []int{2, 3, 4, 4, 3, 5, 4, 3, 2, 4, 5, 4, 3, 4}[d]
			note := ""
			if d == 0 {
				note = "ددلاین پروژه فرداست"
			}
			exec(`INSERT INTO moods(user_id,couple_id,day,mood,energy,stress,tags,note,shared) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,true)`,
				ali, couple, day(-d), am, map[bool]int{true: 1, false: 2}[am <= 2], map[bool]int{true: 3, false: 1}[am <= 2],
				map[bool][]string{true: {"work", "sleep"}, false: {"exercise"}}[am <= 2], note)
		}

		// Sara tracks her cycle and shares it with Ali. Her cycles average 29 days, so today
		// she is in her PMS window with the next period due in two days.
		exec(`INSERT INTO cycle_settings(user_id, cycle_len, period_len, pms_days, share, comforts)
			VALUES ($1, 29, 5, 5, true, '{chocolate,orange_juice,choc_milk,hot_water_bottle,herbal_tea,چای نبات}')`, sara)
		for _, start := range []int{-27, -56, -85, -115} {
			exec(`INSERT INTO periods(id, user_id, start_day, end_day) VALUES ($1,$2,$3,$4)`, newID(), sara, day(start), day(start+4))
		}
		exec(`INSERT INTO cycle_days(user_id, day, flow, symptoms) VALUES ($1,$2,0,'{fatigue,cravings,mood_swings}')`, sara, day(0))

		// Growth goals with six weeks of check-ins from both (visible once the couple has Pro).
		type goal struct {
			title, icon, cadence string
			target               int
			sara, ali            []int // days ago
		}
		for _, g := range []goal{
			{"هر هفته یک غذای جدید", "cooking-pot", "weekly", 1, []int{3, 10, 17, 31, 38}, []int{3, 10, 17, 24, 31, 38}},
			{"پیاده‌روی ۳ بار در هفته", "person-simple-walk", "weekly", 3, []int{1, 4, 8, 9, 12, 15, 16, 22, 29, 30}, []int{1, 8, 9, 15, 22, 23, 29}},
			{"روزی ۱۰ صفحه کتاب", "book-open", "daily", 1, []int{1, 2, 3, 5, 6, 8, 9, 10, 13}, []int{2, 3, 6, 9, 10}},
		} {
			id := newID()
			exec(`INSERT INTO goals(id, couple_id, created_by, title, icon, cadence, target, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				id, couple, sara, g.title, g.icon, g.cadence, g.target, day(-45))
			for who, days := range map[string][]int{sara: g.sara, ali: g.ali} {
				for _, d := range days {
					exec(`INSERT INTO goal_checkins(id, goal_id, user_id, day, rating) VALUES ($1,$2,$3,$4,$5)`, newID(), id, who, day(-d), 4+d%2)
				}
			}
		}
		exec(`UPDATE goal_checkins SET note='پاستای خامه‌ای قارچ؛ علی گفت بهترین غذای این ماه بود!' WHERE user_id=$1 AND day=$2 AND rating>0
			AND goal_id IN (SELECT id FROM goals WHERE couple_id=$3 AND icon='cooking-pot')`, sara, day(-3), couple)

		// Surprise history: past secret plans from each of them, and a gift Sara already gave.
		exec(`INSERT INTO plans(id,couple_id,created_by,title,idea_id,kind,scheduled_on,budget,setting,notes,secret,status) VALUES
			($1,$2,$3,'صبحانه سورپرایز در کافه','new-cafe','food',$4,1,'out','',true,'done'),
			($5,$2,$6,'بلیت کنسرت سنتی','theater','culture',$7,3,'out','',true,'done')`,
			newID(), couple, sara, day(-33), newID(), ali, day(-52))
		exec(`INSERT INTO interest_gifts(interest_id,user_id,gifted_at)
			SELECT id, $2, $3 FROM interests WHERE couple_id=$1 AND title='بازی رومیزی «کاتان»'`, couple, sara, day(-20))

		exec(`INSERT INTO idea_feedback(couple_id,user_id,idea_id,action) VALUES ($1,$2,'stargazing','save'), ($1,$3,'escape-room','save')`, couple, sara, ali)
		exec(`INSERT INTO rewards(id,couple_id,created_by,title) VALUES ($1,$2,$3,'انتخاب فیلم بعدی'), ($4,$2,$5,'معافیت از ظرف‌شستن')`,
			newID(), couple, sara, newID(), ali)
		exec(`INSERT INTO question_log(couple_id,question_id,status) VALUES ($1,'us-1','fav'), ($1,'dreams-3','discussed'), ($1,'childhood-1','discussed')`, couple)

		// Game: a finished round each, plus two rounds from Ali waiting for Sara's guess.
		exec(`INSERT INTO guess_rounds(id,couple_id,question_id,answerer_id,guesser_id,answer,guess,guessed_at) VALUES
			($1,$2,'km-1',$3,$4,1,1,now()), ($5,$2,'km-5',$4,$3,0,2,now()), ($6,$2,'km-17',$3,$4,0,0,now())`,
			newID(), couple, sara, ali, newID(), newID())
		exec(`INSERT INTO guess_rounds(id,couple_id,question_id,answerer_id,guesser_id,answer) VALUES
			($1,$2,'km-3',$3,$4,1), ($5,$2,'km-8',$3,$4,2)`, newID(), couple, ali, sara, newID())
		return err
	})
	if err != nil {
		for _, id := range written {
			os.Remove(filepath.Join(uploadDir, id))
		}
		return fmt.Errorf("seed demo: %w", err)
	}
	slog.Info("seeded demo couple", "sara", SaraEmail, "ali", AliEmail)
	return nil
}
