# Everpair

A private shared space for couples: keep track of what each of you loves, get surprise ideas that fit your partner, plan dates, and keep a shared journal of memories. Built Persian-first (RTL, Jalali calendar) as a fast, installable PWA.

## Run it

```bash
cp .env.example .env   # optional, defaults work locally
docker compose up -d --build
```

Then open **http://localhost:8080**. Sign up, then send the invite link (or 6-character code) to your partner.

| Service | Image | Role |
|---|---|---|
| `web` | nginx + static Svelte build | Serves the app, gzip, caching, proxies `/api` |
| `api` | Go (~19 MB image) | JSON API, auth, uploads, suggestion engine |
| `db`  | PostgreSQL 17 | All data (migrations run automatically on start) |

Data lives in the `pgdata` and `uploads` Docker volumes.

## Demo accounts

On first start, the API seeds a demo couple so every screen has something to show:

| Who | Email | Password |
|---|---|---|
| سارا | `sara@everpair.demo` | `everpair123` |
| علی | `ali@everpair.demo` | `everpair123` |

The demo couple comes with:
- interests for both partners (shared and private) with photos, plus Sara's secret notes about Ali
- occasions and a partner birthday coming up
- upcoming plans, including a secret one from Ali
- four memories, each with two photos and reactions from both partners
- two weeks of moods for both; today Ali shared that he's tired and stressed about a deadline, so Sara's assistant reacts to it
- Sara tracks her cycle and shares it: today she's in her PMS window with the period due in two days, so Ali's assistant suggests her comforts (chocolate, orange juice, chocolate milk) and gentler plans
- past surprises from each partner and a gift Sara already gave
- three growth goals with six weeks of check-ins from both (visible after upgrading to Pro)
- saved ideas, agreed game rewards, and two "how well do you know me?" rounds waiting for Sara's guess

The demo photos are CC0 or public-domain images from Wikimedia Commons, embedded in the API binary; sources are listed in [`backend/internal/seed/photos/CREDITS.md`](backend/internal/seed/photos/CREDITS.md).

Dates are relative to the day you seed, so the demo always looks current. Log in as each partner (for example, one in a private window) to see how privacy works between them.

Seeding runs only when the demo accounts don't exist yet. To start over with fresh demo data, run `docker compose down -v && docker compose up -d`. To turn it off (do this in production), set `SEED_DEMO=false` in `.env`.

## Develop locally

```bash
docker run -d --name everpair-devdb -e POSTGRES_USER=everpair -e POSTGRES_PASSWORD=everpair -e POSTGRES_DB=everpair -p 55432:5432 postgres:17-alpine
cd backend && DATABASE_URL="postgres://everpair:everpair@localhost:55432/everpair?sslmode=disable" go run ./cmd/server
cd frontend && npm install && npm run dev   # http://localhost:5173, proxies /api to :8081
```

## Stack and why

- **Backend: Go 1.23**, standard-library router, `pgx` connection pool, bcrypt. No framework; a single binary that starts in milliseconds.
- **Frontend: Svelte 5 + Vite.** Svelte compiles to plain JS with no virtual DOM. The whole app, icons included, is about 92 KB of gzipped JS plus 9 KB of CSS. Vazirmatn is self-hosted, so it doesn't depend on Google Fonts (which can be unreliable in Iran).
- **Icons: Phosphor, duotone weight** (MIT), shown in soft pastel tiles; no emoji in the UI. Only the ~120 icons listed in `frontend/src/lib/icons.js` are bundled.
- **PostgreSQL**: the data is relational (couples, owners, visibility), so SQL fits better than NoSQL.

## What's built (MVP from the proposal)

| Proposal module | In the app |
|---|---|
| Sign-up and partner invite | Invite link or code. You can start solo; your data moves with you when you join. |
| Interests library | 13 categories with photo, note, priority, price and buy link. Each item is **shared** or **private**. |
| Surprise assistant | Ranks your partner's shared wishes plus **your private clues about them**, filtered by budget, with reasons. Also suggests shared experiences and small gestures. "Gifted" marks are private. |
| Date planner | 37 curated ideas ranked for variety (penalizes recently repeated kinds), by interests, ratings, energy level and budget. Plans can be **secret**: your partner sees only "a surprise is coming" and the date. |
| Memory journal | Photos (resized on the device), story, place, cost. **Each partner rates separately** and says whether they'd do it again; that feeds back into suggestions. Timeline and gallery views. |
| Occasions | Birthdays, anniversary and custom dates. Yearly dates repeat on the **Jalali** calendar. Home shows a countdown and offers surprise ideas. |
| Games | "How well do you know me?" (asynchronous, scored), agreed rewards, and offline pass-and-play cards. |
| Deep questions | 9 categories, about 50 questions. You can skip any question, save favorites, or stop the session. |
| Daily assistant | Home opens with today's brief built from both partners' moods, cycle (if shared), occasions, plans, memories and interests. It suggests a **sentence to say to your partner** (three options, with send/copy/next), a gift, a date that fits both energy levels, a small gesture, tonight's question, a throwback memory, countdowns with prep steps, milestones, and a contextual tip. Every card says why it was chosen. |
| Mood tracker | One-tap daily check-in: mood, energy, stress, causes and a note. **Shared with your partner only if you turn sharing on.** Includes a two-week chart for both of you. It's a reflection tool, not a diagnosis. |
| Cycle and PMS tracker | Offered when gender is set to female. She logs period start and end, flow, symptoms and the comforts that help her (chocolate, orange juice, chocolate milk, tea, hot-water bottle…). It predicts the next period and the PMS window, learns from her history, flags irregular cycles, and asks "did it start?" or "did it end?". **Off for her partner unless she shares**; sharing reveals only the phase and dates, never symptoms. |
| History | Dates and surprises timeline with stats (dates, average rating, days since the last date, surprises given and received). A partner's secret plan is revealed once its day passes. Gifts stay visible only to the giver. |
| Themes and privacy | 5 couple themes (including dark), data export, unlink, and account deletion. |

Remaining phase 2/3 modules (media library, social gallery) are not built yet. The schema and suggestion engine are designed so they can be added.

## Everpair Pro

One subscription per couple: whichever partner buys it, both get Pro.

| | Free | Pro |
|---|---|---|
| Interests | 30 per person | Unlimited |
| Memories | 20 | Unlimited |
| Open plans | 5 at a time | Unlimited |
| Occasions, mood check-in, cycle tracker | Yes | Yes |
| Growth & habits (باهم رشد کنیم) | No | Shared goals, check-ins with photo and note, weekly progress for both, 8-week chart, milestones, assistant nudges |
| Daily assistant | Check-in, partner's mood, one sentence, events, tip | Everything: three sentences, gift, date, gesture, throwback |
| Surprise assistant | Best match of each kind | Full lists |
| Dates and surprises history | No | Yes |
| Mood chart | 7 days | 30 days |
| Deep questions | Light categories | All 9 categories |
| Two-player cards | Truth deck | All decks |
| Photos per memory | 3 | 30 |
| Themes | Rose | All 5 |

Plans: monthly 149,000 toman, yearly 1,430,000 toman (20% cheaper than 12 months).

Free users see a small usage counter (for example «۹ از ۳۰») that opens the upgrade sheet. Limits are enforced by the API: a locked request returns HTTP 402 with `code: "pro_required:<feature>"`, and the app opens the upgrade sheet for that feature.

**Payments are mocked in this version.** With `BILLING_MODE=mock` (the default), tapping pay completes instantly, records a `MOCK-…` receipt and extends Pro. No money moves and no card details are asked for. A real gateway (for example ZarinPal) would replace the `checkout` handler in `backend/internal/api/billing.go`. The demo couple starts on the free plan, so you can try the purchase flow.

## Privacy model

- Calendar days follow Tehran time on both server and client (`APP_TZ` changes the server side).
- Every query is scoped to the user's couple. Visibility is enforced on the server, never only in the UI.
- Interests have an `owner` and a `subject`. Notes you write about your partner are always private to you.
- Uploaded photos are served only to members of the couple they belong to.
- Sessions use an httpOnly, SameSite cookie. State-changing requests require a custom header (CSRF guard). Login and signup are rate-limited.

## Architecture

### Overview

Everpair is a **modular monolith**: one Go API process, one PostgreSQL database and a static Svelte PWA served by nginx. All three run under Docker Compose.

```mermaid
flowchart LR
  subgraph Client["Phone or desktop browser"]
    PWA["Svelte 5 PWA<br/>RTL, Jalali, Phosphor icons"]
    SW["Service worker<br/>app-shell cache"]
  end
  subgraph Web["web: nginx"]
    Static["Static build<br/>/assets immutable cache"]
    Proxy["/api reverse proxy"]
  end
  subgraph API["api: Go binary"]
    MW["recover, CSRF guard, session auth"]
    Domain["Domain handlers<br/>interests, memories, plans, moods,<br/>cycle, goals, play, billing"]
    Engines["Engines<br/>suggestions, daily assistant,<br/>cycle prediction, goal progress"]
    Embedded["Embedded<br/>migrations, catalogs, seed photos, tzdata"]
  end
  DB[("PostgreSQL 17<br/>volume: pgdata")]
  Files[("Uploads<br/>volume: uploads")]

  PWA <--> SW
  PWA -- HTTPS --> Static
  PWA -- "JSON + cookie" --> Proxy --> MW --> Domain --> Engines
  Domain --> DB
  Domain --> Files
```

| Service | Tech | Image | Port | Responsibility |
|---|---|---|---|---|
| `web` | nginx 1.27 + Vite build of Svelte 5 | ~50 MB | 8080 → 80 | Serves the PWA, gzip, cache headers, security headers, proxies `/api` |
| `api` | Go 1.23, `net/http`, `pgx/v5` | ~19 MB (Alpine) | 8081 (internal) | Auth, domain logic, file storage, engines, migrations and seeding at startup |
| `db` | PostgreSQL 17 (Alpine) | official | 5432 (internal) | All persistent data |

**Design principles**

- **Couple-scoped tenancy.** Every content row has a `couple_id`, and every query filters by the caller's couple. Per-user privacy rules (owner, subject, `shared`, `secret`) are applied in SQL, never only in the UI.
- **Server-enforced product rules.** Pro features and free-plan limits are checked in the API, which returns `402` with a machine-readable code.
- **Explainable, rule-based intelligence.** Suggestions and the daily assistant are deterministic rules over data the couple entered, and every card carries its reason. No external AI service is called.
- **Persian-first.** RTL layout, Jalali calendar on both server and client, Tehran time zone for "today", and Persian digits in the UI.
- **Small and fast.** No framework on the server and no virtual DOM on the client. Static content (ideas, questions, comfort catalog, seed photos) is compiled into the binary.

### Backend

| Package | Responsibility |
|---|---|
| `cmd/server` | Startup: config from env, DB connect with retry, migrations, optional demo seed, HTTP server with timeouts and graceful shutdown |
| `internal/db` | Connection pool (max 20 conns) and an embedded, ordered, transactional migration runner (`schema_migrations` table) |
| `internal/clock` | App time zone (`APP_TZ`, default `Asia/Tehran`) and "today"; tzdata embedded |
| `internal/seed` | Idempotent demo couple with embedded CC0 photos |
| `internal/api` | HTTP handlers, middleware, engines and catalogs (files below) |

| File in `internal/api` | Contents |
|---|---|
| `server.go` | Route table, middleware, JSON and error helpers, input cleaning, `Date` type |
| `auth.go` | Signup, login, logout, session cookie, auth middleware, rate limiter |
| `account.go` | Profile, couple (invite, join, leave, theme), data export, account deletion |
| `files.go` | Image upload (type sniffing, 8 MB limit) and couple-scoped file serving |
| `interests.go`, `occasions.go`, `plans.go`, `memories.go` | Core content domains with visibility rules |
| `catalog.go` | Built-in date ideas, deep questions, "know me" questions |
| `suggest.go` | Idea ranking, surprise assistant, idea feedback |
| `assistant.go`, `assistant_catalog.go` | Daily brief engine and its Persian message, tip and comfort library |
| `mood.go` | Daily mood check-ins |
| `cycle.go`, `cycle_predict.go` | Cycle tracker API and the prediction algorithm |
| `goals.go` | Shared goals, check-ins, weekly progress, milestones |
| `history.go` | Dates and surprises timeline with stats |
| `play.go` | Deep questions, "how well do you know me" rounds, rewards |
| `billing.go` | Plans, mock checkout, Pro status, free-plan usage and limits |
| `clock.go` | Jalali conversion and next yearly occurrence on the server |

**Request lifecycle**

1. nginx forwards `/api/*` to the API with `X-Real-IP`.
2. `recoverer` turns panics into a 500 response.
3. `csrfGuard` rejects any non-GET request without the `X-Everpair: 1` header.
4. The mux routes by method and path (Go 1.22 patterns).
5. `auth` loads the session by the SHA-256 hash of the cookie token and joins the user.
6. The handler validates input (`clean`, `parseDate`, `oneOf`, `clamp`), runs couple-scoped SQL, and writes JSON.
7. Errors are typed (`apiError{status, msg, code}`). Unknown errors are logged and returned as a generic Persian message.

### Data model

```mermaid
erDiagram
  couples ||--|{ users : "has 1-2"
  users ||--o{ sessions : ""
  couples ||--o{ uploads : ""
  couples ||--o{ interests : ""
  users ||--o{ interests : "owner / subject"
  interests ||--o{ interest_gifts : "private gift marks"
  couples ||--o{ occasions : ""
  couples ||--o{ plans : ""
  couples ||--o{ memories : ""
  memories ||--o{ memory_photos : ""
  uploads ||--o{ memory_photos : ""
  memories ||--o{ memory_reactions : "one per partner"
  couples ||--o{ moods : ""
  users ||--o{ moods : "one per day"
  users ||--o| cycle_settings : "opt-in"
  users ||--o{ periods : ""
  users ||--o{ cycle_days : ""
  couples ||--o{ goals : ""
  goals ||--o{ goal_checkins : "one per user per day"
  couples ||--o{ guess_rounds : ""
  couples ||--o{ question_log : ""
  couples ||--o{ rewards : ""
  couples ||--o{ idea_feedback : ""
  users ||--o{ assistant_log : ""
  couples ||--o{ payments : ""
```

**Conventions**

- **IDs:** 16-character random strings (`text`), generated in Go.
- **Dates:** calendar dates are `date`; moments are `timestamptz`. "Today" is the Tehran calendar day.
- **Money:** whole toman in `bigint`.
- **Optional values:** optional text is `''` instead of `NULL`. Optional dates are `NULL`.
- **Deletes:** deleting a couple or user cascades to its content. Payments keep their row with `user_id` set to `NULL`.
- **Tenancy:** content tables carry `couple_id`. Joining a partner moves the joiner's rows to the shared couple. Leaving moves the leaver's own rows to a fresh couple.

| Table | Purpose | Key columns | Visibility rule |
|---|---|---|---|
| `couples` | A private space for 1–2 people | `invite_code` (unique), `anniversary`, `theme`, `pro_until`, `pro_plan`, `auto_renew` | Members only |
| `users` | Accounts | `email` (unique), `password_hash` (bcrypt), `name`, `avatar` (icon key), `birthday`, `gender`, `couple_id` | Partner sees name, avatar, birthday, gender |
| `sessions` | Login sessions | `token_hash` (SHA-256 of cookie), `expires_at` (60 days) | Server only |
| `uploads` | Stored images | `owner_id`, `mime`, `size`; file at `UPLOAD_DIR/<id>` | Couple members |
| `interests` | Wishlist items and secret notes | `owner_id`, `subject_id`, `category`, `priority` 1–3, `price`, `link`, `image_id`, `visibility` | Owner always; others only if `shared`. Notes about the partner (`owner ≠ subject`) are always private |
| `interest_gifts` | "I already gifted this" | PK (`interest_id`, `user_id`) | The marker only |
| `occasions` | Birthdays, anniversaries, custom dates | `kind`, `date`, `yearly` (Jalali recurrence), `secret` | Creator, or both if not `secret` |
| `plans` | Upcoming dates | `idea_id`, `kind`, `scheduled_on`, `budget` 0–3, `setting`, `secret`, `status` | Partner's `secret` plan is masked until done or its day passes |
| `memories` | Journal entries | `happened_on`, `place`, `cost`, `kind`, `idea_id`, `story` | Both partners |
| `memory_photos` | Ordered photos per memory | PK (`memory_id`, `upload_id`), `position` | Both |
| `memory_reactions` | Each partner's rating | `rating` 1–5, `again` −1/0/1, `note` | Both |
| `moods` | Daily check-in | PK (`user_id`, `day`), `mood` 1–5, `energy` 1–3, `stress` 0–3, `tags[]`, `note`, `shared` | Owner; partner only if `shared` |
| `cycle_settings` | Cycle tracking opt-in | `cycle_len`, `period_len`, `pms_days`, `share`, `comforts[]` (catalog keys or her own text) | Owner; partner sees phase, dates and comforts only if `share` |
| `periods` | Period log | `start_day` (unique per user), `end_day` | Owner only |
| `cycle_days` | Daily flow and symptoms | PK (`user_id`, `day`), `flow` 0–3, `symptoms[]` | Owner only |
| `goals` | Shared growth goals | `title`, `icon`, `cadence` (daily/weekly), `target` 1–7, `archived` | Both (Pro) |
| `goal_checkins` | Sessions per goal | unique (`goal_id`, `user_id`, `day`), `rating`, `note`, `photo_id` | Both (Pro) |
| `idea_feedback` | Saved or dismissed ideas | PK (`user_id`, `idea_id`), `action` | Dismissals are per user; saves are shared |
| `question_log` | Deep question progress | PK (`couple_id`, `question_id`), `status` (discussed, skipped, fav) | Both |
| `guess_rounds` | "How well do you know me" | `answerer_id`, `guesser_id`, `answer`, `guess` | The answer stays hidden from the guesser until they guess |
| `rewards` | Agreed game rewards | `title` | Both |
| `assistant_log` | What the assistant showed or the user used | PK (`user_id`, `item_key`, `action`) | Server only; used sentences are not repeated for 30 days |
| `payments` | Receipts | `plan`, `amount`, `status`, `provider` (`mock`), `ref` | Both |
| `schema_migrations` | Applied migrations | `version` | Server only |

| Migration | Adds |
|---|---|
| `001_init` | Couples, users, sessions, uploads, interests, gifts, occasions, plans, memories, photos, reactions, idea feedback, questions, games, rewards |
| `002_mood_assistant` | `moods`, `assistant_log` |
| `003_billing` | Pro fields on `couples`, `payments` |
| `004_cycle` | `users.gender`, `cycle_settings`, `periods`, `cycle_days` |
| `005_goals` | `goals`, `goal_checkins` |

### API

**Conventions**

- **Format:** base path `/api`, JSON in and out, and a session cookie `ep_session` (httpOnly, SameSite=Lax, `Secure` when `COOKIE_SECURE=true`).
- **CSRF:** every non-GET request must send `X-Everpair: 1`.
- **Errors:** `{"error": "<Persian message>"}`, plus `"code"` for machine-readable cases. A Pro lock returns `402` with `code: "pro_required:<feature>"`.
- **Auth:** every endpoint except `health`, `signup`, `login` and `logout` requires a session.

| Area | Endpoints |
|---|---|
| Health | `GET /health` |
| Auth | `POST /auth/signup` (optional `invite_code`), `POST /auth/login`, `POST /auth/logout` |
| Account | `GET /me`, `PATCH /me`, `DELETE /me` (password), `GET /me/export` |
| Couple | `PATCH /couple` (anniversary, theme), `POST /couple/join`, `POST /couple/leave`, `POST /couple/invite` (new code) |
| Files | `POST /uploads` (multipart `file`), `GET /files/{id}` |
| Interests | `GET /interests?subject=me\|partner`, `POST /interests`, `PATCH /interests/{id}`, `DELETE /interests/{id}`, `POST /interests/{id}/gifted` |
| Occasions | `GET /occasions`, `POST /occasions`, `PATCH /occasions/{id}`, `DELETE /occasions/{id}` |
| Plans | `GET /plans?status=planned\|done\|cancelled`, `POST /plans`, `PATCH /plans/{id}`, `DELETE /plans/{id}` |
| Memories | `GET /memories`, `POST /memories`, `GET /memories/{id}`, `PATCH /memories/{id}`, `DELETE /memories/{id}`, `PUT /memories/{id}/reaction`, `POST /memories/{id}/photos`, `DELETE /memories/{id}/photos/{upload}` |
| Ideas and suggestions | `GET /ideas`, `POST /ideas/{id}/feedback`, `GET /suggest/ideas?budget&setting&energy&minutes&kind&gestures&shuffle&limit`, `GET /suggest/today`, `GET /suggest/surprise?budget` |
| Daily assistant | `GET /assistant/today`, `POST /assistant/feedback` |
| Mood | `GET /moods?days`, `PUT /moods/today` |
| Cycle | `GET /cycle`, `PUT /cycle/settings`, `POST /cycle/start`, `POST /cycle/end`, `PUT /cycle/today`, `DELETE /cycle/periods/{id}` |
| Goals (Pro) | `GET /goals?archived=1`, `POST /goals`, `GET /goals/{id}`, `PATCH /goals/{id}`, `DELETE /goals/{id}`, `POST /goals/{id}/checkins`, `DELETE /goals/{id}/checkins/{cid}` |
| History (Pro) | `GET /history` |
| Play | `GET /questions/categories`, `GET /questions/next?cat&exclude`, `GET /questions/favorites`, `POST /questions/{id}/log`, `GET /games/state`, `GET /games/question`, `POST /games/rounds`, `POST /games/rounds/{id}/guess`, `GET /rewards`, `POST /rewards`, `DELETE /rewards/{id}` |
| Billing | `GET /billing` (plans, Pro status, payments, usage, limits), `POST /billing/checkout`, `POST /billing/cancel` |

### Engines

**Idea ranking (`suggest.go`)**

Each idea starts with a score of 1, then:

- +0.7 for each of its tags that matches one of your interests, and +0.9 (plus a boost in surprise mode) for each that matches your partner's.
- −1.2 / position for each recent date or plan of the same kind (variety). If none of the recent ones match, +0.4 with the reason "different from recent plans".
- +0.8 when that kind of date averaged at least 4 hearts, −0.8 if you've already done that idea, and +1 if saved.
- A small per-day random offset, so the order changes daily but stays stable within a day.
- Excluded entirely: ideas you dismissed in the last 45 days, and ideas either partner marked "not again".
- Filters: budget tier, home or out, energy and duration.

**Daily assistant (`assistant.go`)**

1. **Collect the brief.** Both moods (the partner's only if shared), her cycle status (the partner's only if shared), occasions in the next 14 days on the Jalali calendar, today's plans, past memories (recent, best-rated, throwback), goals, used sentences, and asked questions.
2. **Pick message situations, most specific first.** Occasion today, the partner's period or PMS, the partner's low mood, stress or tiredness, a plan today, a date just recorded, your own low mood, period or PMS, an occasion soon, 14+ days since the last date, morning or night, and finally general affection.
3. **Build cards with priorities.** Check-in (100), own cycle (93–94), partner mood (92), partner care (91), plan today (87–88), message (85), occasions (70–98, sooner ranks higher), partner cycle heads-ups (77–78), milestones (75), gift (60), locked teaser (58), date (55), goal (52), gesture (50), question (40), throwback (35), tip (30–31; a self-care tip after several low days is 80). Cards are sorted by priority, and every card says why it was suggested.
4. **Trim for the free plan.** Gift, date, gesture and throwback are replaced by one "locked" card, and the message keeps one option.

**Cycle prediction (`cycle_predict.go`)**

- **Learning:** cycle length is the average gap between the last 6 period starts (gaps of 15–60 days only). Period length is the average logged duration.
- **Irregularity:** if the spread between gaps is more than 7 days, the cycle is flagged irregular and predictions show ± half the spread.
- **Phases:** `period` (logged, or open for up to 10 days, with "did it end?" after the usual length), `pms` (the configured number of days before the next start), `late` (past the predicted start), or `normal`.

**Goals (`goals.go`)**

- Progress is counted for today (daily goals) or since Saturday (weekly goals).
- "Together" counts the days both partners checked in. Milestones are at 1, 5, 10, 25, 50, 100 and 200 sessions together.
- There are no streaks.

**Pro enforcement**

| Feature | Where |
|---|---|
| Full assistant brief | `assistantToday` trims cards |
| Full surprise lists | `suggestSurprise` returns one of each and `locked: true` |
| History | `history` → 402 |
| 30-day mood chart | `listMoods` clamps to 7 days and sets `limited` |
| Deep question categories | `questionCategories` marks them `locked`; `nextQuestion` → 402 |
| Photos per memory (3 free) | `attachPhotos` → 402 |
| Themes other than rose | `updateCouple` → 402 |
| Goals | every goals endpoint (except delete) → 402 |
| Free limits: 30 interests per person, 20 memories, 5 open plans | `checkLimit` in the create handlers → 402 |
| Card decks | client side (offline content) |

### Frontend

| Path | Contents |
|---|---|
| `src/App.svelte` | Route table and auth gate; mounts the tab bar, upgrade sheet, toasts and dialogs |
| `src/routes/` | One component per screen: Home, Interests, Surprise, Plan, Memories, MemoryDetail, Mood, Cycle, Goals, GoalDetail, History, Play, KnowMe, Questions, Cards, Settings, Welcome, Onboarding, Join |
| `src/components/` | Shared UI: bottom `Sheet`, `AssistantFeed`, forms, `Paywall`, `IconTile`, `ComfortPicker`, `DateField` (Jalali), `PhotoPicker`, `Fab`, `UsageMeter`… |
| `src/lib/state.svelte.js` | Session, router, toasts, confirm dialog, upgrade-sheet state, and the query cache |
| `src/lib/api.js` | Fetch wrapper (CSRF header, typed errors, 401 → sign-out, 402 → upgrade sheet) |
| `src/lib/jalali.js`, `format.js` | Jalali conversion, Tehran "today", Persian numbers and toman, relative dates |
| `src/lib/icons.js` | Registry of 170 Phosphor icons, imported one by one so only used icons ship |
| `src/lib/constants.js` | Categories, moods, cycle comforts and symptoms, goal templates, Pro features |
| `src/lib/image.js` | On-device photo resize (max 1600 px, JPEG) before upload |

- **Routing:** a small history-API router. Same-origin links are intercepted, and each route is keyed so pages remount cleanly.
- **Data:** `query(url)` is a shared, reactive stale-while-revalidate cache. Cached data renders instantly while a fresh copy loads, mutations patch the cache optimistically, and `invalidate(prefix)` refetches. Data also refreshes when the app regains focus.
- **Sheets:** one shared stack locks page scroll while any sheet is open. Escape closes only the top sheet.
- **PWA:** the service worker fetches pages network-first (so new deploys show up) and serves hashed assets cache-first.
- **Size:** about 125 KB gzipped JS and 11 KB CSS. Vazirmatn is self-hosted.

### Security

- **Passwords:** bcrypt.
- **Sessions:** random 32-byte tokens, stored only as SHA-256 hashes, valid for 60 days, in an httpOnly SameSite cookie.
- **CSRF:** custom-header guard on state-changing requests.
- **Rate limiting:** login (per IP and email) and signup (per IP), 10 tries per 10 minutes, in memory.
- **Uploads:** content-type sniffed (JPEG, PNG, WebP or GIF only), 8 MB maximum, served only to the owning couple with `nosniff`.
- **SQL:** parameterized queries everywhere. Bounded body size (1 MB JSON). Input length limits.
- **nginx headers:** `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`.
- **User control:** data export and full account deletion (files removed from disk).

### Deployment and configuration

`docker compose up -d --build` starts `db`, then `api` (after the DB healthcheck), then `web` (after the API healthcheck). The API applies migrations at boot and seeds the demo couple when enabled.

| Variable | Default | Used by | Meaning |
|---|---|---|---|
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | `everpair` | db, api | Database credentials |
| `DATABASE_URL` | built from the above | api | Postgres connection string |
| `PORT` | `8081` | api | API listen port |
| `UPLOAD_DIR` | `/data/uploads` | api | Image storage (volume `uploads`) |
| `COOKIE_SECURE` | `false` | api | Set `true` behind HTTPS |
| `SEED_DEMO` | `true` | api | Create the demo couple on first start |
| `BILLING_MODE` | `mock` | api | `mock` completes checkout instantly without charging |
| `APP_TZ` | `Asia/Tehran` | api | Time zone for "today" |
| `WEB_PORT` | `8080` | web | Published port |

**Scaling notes**

- The API is stateless except for the in-memory rate limiter. Running several replicas would need a shared limiter (for example Redis) and object storage (S3 compatible) instead of the local `uploads` volume.
- Real payments need a gateway adapter in `billing.go` and webhook verification.
- Reminders are in-app today. Push notifications would need Web Push (VAPID) plus a scheduler.

### Testing

```bash
cd backend && go test ./...
```

The tests cover:

- Jalali ↔ Gregorian round trip from 1950 to 2100, including leap years
- Weeks starting on Saturday
- Cycle prediction: learning, PMS, late, ongoing, open period, irregular

User flows were checked in the browser on the Docker build.

### Repository layout

```
backend/
  cmd/server/            entry point
  internal/api/          handlers, engines, catalogs, tests
  internal/clock/        app time zone
  internal/db/           pool + migrations/*.sql
  internal/seed/         demo data + photos/ (CC0, CREDITS.md)
  Dockerfile
frontend/
  src/routes/            screens
  src/components/        shared UI
  src/lib/               state, api, Jalali, icons, constants
  public/                icons, manifest, service worker
  nginx.conf, Dockerfile
docker-compose.yml, .env.example
```
