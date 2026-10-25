// Package seed fills an empty database with a demo couple so the app can be explored right away.
package seed

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log/slog"
	"os"
	"path/filepath"
	"time"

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
	t := time.Now().AddDate(0, 0, offset)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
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

	var photos []string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		couple, sara, ali := newID(), newID(), newID()
		exec := func(sql string, args ...any) {
			if err == nil {
				_, err = tx.Exec(ctx, sql, args...)
			}
		}

		exec(`INSERT INTO couples(id, invite_code, anniversary, theme) VALUES ($1,'DEMO42',$2,'rose')`, couple, day(-3*365-40))
		exec(`INSERT INTO users(id,email,password_hash,name,avatar,birthday,couple_id) VALUES
			($1,$2,$3,'سارا','cat',$4,$5), ($6,$7,$3,'علی','dog',$8,$5)`,
			sara, SaraEmail, string(hash), day(-29*365+9), couple, ali, AliEmail, day(-31*365+21))

		// Interests: each person's wishlist (shared + private) and Sara's secret clues about Ali.
		type interest struct {
			owner, subject, cat, title, note, link, vis string
			prio                                        int
			price                                       int64
		}
		for _, it := range []interest{
			{sara, sara, "flower", "رز صورتی", "دسته‌گل کوچک، بدون کاغذ کادوی براق", "", "shared", 3, 450_000},
			{sara, sara, "book", "کتاب «بلندی‌های بادگیر»", "نسخه جلد سخت با ترجمه خوب", "https://www.iranketab.ir", "shared", 2, 380_000},
			{sara, sara, "cafe", "کافه لمیز", "می‌خواهم کیک هویجش را امتحان کنم", "", "shared", 2, 0},
			{sara, sara, "hobby", "کلاس سفالگری", "یک جلسه آزمایشی دونفره", "", "shared", 3, 1_800_000},
			{sara, sara, "travel", "سفر به ماسوله", "پاییز، وقتی مه دارد", "", "shared", 2, 0},
			{sara, sara, "music", "کنسرت همایون شجریان", "", "", "shared", 1, 3_500_000},
			{sara, sara, "gift", "عطر گل یاس", "فعلاً برای خودم نگه می‌دارم", "", "private", 2, 2_200_000},
			{ali, ali, "book", "کتاب «ملت عشق»", "نسخه جلد سخت", "https://www.iranketab.ir", "shared", 3, 350_000},
			{ali, ali, "music", "صفحه وینیل پینک فلوید", "آلبوم The Dark Side of the Moon", "", "shared", 2, 2_500_000},
			{ali, ali, "game", "بازی رومیزی «کاتان»", "", "", "shared", 2, 1_200_000},
			{ali, ali, "food", "سوشی", "سالمون، بدون واسابی زیاد", "", "shared", 3, 0},
			{ali, ali, "fun", "اتاق فرار ترسناک", "", "", "shared", 1, 600_000},
			{ali, ali, "gift", "ساعت هوشمند", "هنوز مطمئن نیستم", "", "private", 1, 9_000_000},
			{sara, ali, "flower", "آفتابگردان", "گفت آفتابگردان حالش را خوب می‌کند", "", "private", 2, 300_000},
			{sara, ali, "gift", "کیف پول چرمی قهوه‌ای", "کیف فعلی‌اش پاره شده؛ خودش نگفته", "", "private", 3, 1_500_000},
		} {
			exec(`INSERT INTO interests(id,couple_id,owner_id,subject_id,category,title,note,link,priority,price,visibility)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
				newID(), couple, it.owner, it.subject, it.cat, it.title, it.note, it.link, it.prio, it.price, it.vis)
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

		// Memories with generated photos and both partners' reactions.
		type memory struct {
			title, place, kind, idea, story string
			daysAgo                         int
			cost                            int64
			colors                          [2]color.RGBA
			sara, ali                       [2]int // rating, again
		}
		for _, m := range []memory{
			{"قدم‌زدن در دربند", "دربند، تهران", "outdoor", "nature-hike", "باران گرفت و زیر سایبان یک چایخانه پناه گرفتیم. بهترین چای عمرمان بود.", 9, 350_000,
				[2]color.RGBA{{0xa9, 0xc4, 0xae, 255}, {0x4f, 0x72, 0x59, 255}}, [2]int{5, 1}, [2]int{4, 1}},
			{"اولین کلاس سفالگری", "کارگاه سفال گلستان", "creative", "pottery-workshop", "لیوان علی کج شد ولی گفتیم همین‌طوری قشنگ‌تر است.", 24, 1_800_000,
				[2]color.RGBA{{0xe8, 0xc3, 0x9e, 255}, {0x9b, 0x6a, 0x45, 255}}, [2]int{5, 1}, [2]int{5, 1}},
			{"شب فیلم خانگی", "خانه", "home", "movie-marathon", "سه فیلم میازاکی پشت سر هم، با پاپ‌کورن کاراملی.", 40, 0,
				[2]color.RGBA{{0xb8, 0xac, 0xd8, 255}, {0x5d, 0x4e, 0x8c, 255}}, [2]int{4, 0}, [2]int{3, 0}},
			{"کافه کتاب انقلاب", "خیابان انقلاب", "food", "bookstore-date", "برای هم کتاب انتخاب کردیم بدون اینکه دیگری ببیند.", 61, 420_000,
				[2]color.RGBA{{0xd9, 0xb8, 0xae, 255}, {0x8b, 0x5e, 0x54, 255}}, [2]int{5, 1}, [2]int{4, 0}},
		} {
			id := newID()
			exec(`INSERT INTO memories(id,couple_id,created_by,title,happened_on,place,cost,kind,idea_id,story)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
				id, couple, sara, m.title, day(-m.daysAgo), m.place, m.cost, m.kind, m.idea, m.story)
			exec(`INSERT INTO memory_reactions(memory_id,user_id,rating,again,note) VALUES ($1,$2,$3,$4,''), ($1,$5,$6,$7,'')`,
				id, sara, m.sara[0], m.sara[1], ali, m.ali[0], m.ali[1])
			for i := 0; i < 2 && err == nil; i++ {
				upload := newID()
				var data []byte
				if data, err = photo(m.colors, i); err != nil {
					break
				}
				if err = os.WriteFile(filepath.Join(uploadDir, upload), data, 0o644); err != nil {
					break
				}
				photos = append(photos, upload)
				exec(`INSERT INTO uploads(id,couple_id,owner_id,mime,size) VALUES ($1,$2,$3,'image/jpeg',$4)`, upload, couple, sara, len(data))
				exec(`INSERT INTO memory_photos(memory_id,upload_id,position) VALUES ($1,$2,$3)`, id, upload, i)
			}
		}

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
		for _, p := range photos {
			os.Remove(filepath.Join(uploadDir, p))
		}
		return fmt.Errorf("seed demo: %w", err)
	}
	slog.Info("seeded demo couple", "sara", SaraEmail, "ali", AliEmail)
	return nil
}

// photo renders a soft diagonal gradient with a few light circles, standing in for a real picture.
func photo(c [2]color.RGBA, variant int) ([]byte, error) {
	const w, h = 960, 640
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	type circle struct{ x, y, r float64 }
	circles := []circle{{0.25, 0.35, 120}, {0.7, 0.6, 170}, {0.85, 0.2, 70}}
	if variant == 1 {
		circles = []circle{{0.6, 0.3, 140}, {0.2, 0.7, 110}, {0.45, 0.8, 60}}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := (float64(x)/w + float64(y)/h) / 2
			if variant == 1 {
				t = 1 - t
			}
			r := float64(c[0].R)*(1-t) + float64(c[1].R)*t
			g := float64(c[0].G)*(1-t) + float64(c[1].G)*t
			b := float64(c[0].B)*(1-t) + float64(c[1].B)*t
			for _, ci := range circles {
				dx, dy := float64(x)-ci.x*w, float64(y)-ci.y*h
				if dx*dx+dy*dy < ci.r*ci.r {
					r, g, b = r+(255-r)*0.18, g+(255-g)*0.18, b+(255-b)*0.18
				}
			}
			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82})
	return buf.Bytes(), err
}
