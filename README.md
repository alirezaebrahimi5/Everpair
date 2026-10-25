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

## Layout

```
backend/   Go API (cmd/server, internal/api, internal/db/migrations, internal/seed)
frontend/  Svelte app (src/routes, src/components, src/lib), nginx.conf
docker-compose.yml
```
