# PRD: ChoreBounty — Family Chore Tracker & Financial Education App

**Version:** 1.0  
**Status:** Final — Ready for Implementation  
**Repository:** https://github.com/roman-kulish/chore-bounty  
**Scope:** v1 (YAML config, core features, AI summaries, PWA)

---

## 1. Overview

ChoreBounty replaces a printed weekly chore sheet with a private family web application. Kids log completed tasks daily; parents review, award money, and run the weekly family meeting from within the app. Gamification (points, streaks, AI summaries, unique weekly badges) makes participation engaging for children.

**Design principle:** Simple to host, simple to use. One Docker container, one config file.

---

## 2. Goals & Non-Goals

### Goals (v1)
- Replace the printed chore sheet with a web + PWA interface
- Per-child task tracking across a 7-day week
- Parent week-close flow with configurable awards and AI summaries
- AI-generated weekly badge (image + title) per child
- Daily AI progress blurbs (per-child + family-wide) cached in DB
- Wishlist with 72-hour cooldown, 10-day expiry, and "buy it twice" visual indicator
- Cloudflare ZeroTrust authentication (email-based, no passwords in app)
- Offline-capable PWA

### Non-Goals (v1 → v2)
- Parent admin UI for user/task management (v1 uses YAML only)
- Browser push notifications
- External bank/balance sync
- Multi-family / multi-tenant support

---

## 3. Users & Roles

| Role | Source | Capabilities |
|---|---|---|
| **Parent** | `config.yaml` | All child actions + manage tasks, close weeks, set awards, remove any completion entry, manage wishlists |
| **Child** | `config.yaml` | Tick tasks (today or past days, current week only), add one-off tasks, manage own wishlist items |

---

## 4. Authentication

1. **Cloudflare ZeroTrust** (Access) handles all login via email OTP
2. CF injects `Cf-Access-Jwt-Assertion` header on every request to the origin
3. Go backend verifies the JWT using the team domain + AUD (configured in env vars)
4. Email extracted from JWT → matched against config → role assigned
5. Backend issues a signed session JWT (short-lived, HttpOnly cookie)
6. Unknown emails (not in config) are rejected with `403`

Kids use their personal email accounts. No passwords stored anywhere in the app.

Development mode: when `CF_ACCESS_AUD` is empty, the backend accepts an
`X-Debug-Email` header for local testing without CF Access.

---

## 5. Configuration Schema (`config.yaml`)

```yaml
app:
  name: "ChoreBounty"
  currency: "$"
  week_default_award: 5.00     # default award per child per week
  week_start: "monday"         # week display order (week always ends Sunday)

ai:
  openrouter_api_key: "${OPENROUTER_API_KEY}"  # override with env var
  text_model: "openai/gpt-4o-mini"
  image_model: "openai/dall-e-3"
  progress_blurb_ttl_hours: 6  # how often mid-week blurb regenerates

children:
  - id: emily
    name: Emily
    email: emily@family.example
    color: "#FF6B9D"
    avatar: avatars/emily.png          # relative to /data
    initial_balance: 42.00

  - id: richard
    name: Richard
    email: richard@family.example
    color: "#4ECDC4"
    avatar: avatars/richard.png
    initial_balance: 38.50

parents:
  - name: Mum
    email: mum@family.example
    avatar: avatars/mum.png
  - name: Dad
    email: dad@family.example
    avatar: avatars/dad.png

task_templates:
  - name: "Pantry Audit"
    description: "Check for expired items; organize snacks."
    applicable_to: all               # all | [emily, richard]
    days: all                        # all | [mon, tue, wed, thu, fri, sat, sun]

  - name: "Homework"
    description: "Finish homework for Saturday school."
    applicable_to: [emily]
    days: [sat]

  - name: "Pet Care"
    description: "Feed Timka & Marsy; brushing and playing."
    applicable_to: all
    days: all
```

---

## 6. Data Model

```
weeks
  id            INTEGER PK
  start_date    TEXT           YYYY-MM-DD
  end_date      TEXT           YYYY-MM-DD (always Sunday)
  status        TEXT           active | pending_review | closed
  locked_at     DATETIME       set when Sunday midnight triggers auto-lock
  closed_at     DATETIME       set when parent completes week-close flow

week_tasks
  id            INTEGER PK
  week_id       INTEGER FK → weeks
  name          TEXT
  description   TEXT
  applicable_to TEXT           JSON array of child IDs; [] means all
  days          TEXT           JSON array: ["mon","tue","wed","thu","fri","sat","sun"]
  source        TEXT           template | custom
  created_by    TEXT           email of creator

task_completions
  id            INTEGER PK
  week_task_id  INTEGER FK → week_tasks
  child_id      TEXT           child email
  day           TEXT           mon|tue|wed|thu|fri|sat|sun
  completed_at  DATETIME
  UNIQUE(week_task_id, child_id, day)

week_awards
  id            INTEGER PK
  week_id       INTEGER FK → weeks
  child_id      TEXT           child email
  amount        REAL           configurable, defaulted from config
  awarded       INTEGER        0 | 1
  notes         TEXT           optional parent note
  recorded_at   DATETIME
  UNIQUE(week_id, child_id)

ai_summaries                   permanent, written once at week close
  id            INTEGER PK
  week_id       INTEGER FK → weeks
  child_id      TEXT           child email
  summary_text  TEXT
  badge_title   TEXT
  badge_image_path TEXT        relative path under /data/badges/
  generated_at  DATETIME
  UNIQUE(week_id, child_id)

ai_progress_cache              ephemeral, regenerated on TTL
  id            INTEGER PK
  subject       TEXT           child email OR '__family__'
  blurb_text    TEXT
  generated_at  DATETIME
  UNIQUE(subject)

wishlist_items
  id                  INTEGER PK
  child_id            TEXT           owner email
  name                TEXT
  price               REAL           optional
  added_at            DATETIME
  cooldown_expires_at DATETIME       added_at + 72h
  expires_at          DATETIME       added_at + 10 days
  removed_at          DATETIME       NULL = active
  removed_by          TEXT           email of remover

earnings_ledger
  id            INTEGER PK
  child_id      TEXT           child email
  week_id       INTEGER FK → weeks
  amount        REAL
  recorded_at   DATETIME
  UNIQUE(child_id, week_id)
```

**Balance calculation (runtime):**
```
balance = config.initial_balance + SUM(earnings_ledger WHERE child_id = ? AND awarded = 1)
```

---

## 7. Feature Specifications

### 7.1 Week State Machine

```
active ──(Sunday 23:59 auto-lock)──► pending_review ──(parent closes)──► closed
                                           │
                              AI summary generated automatically
                              Chore sheet locked (read-only for all)
                              New week opened for Monday simultaneously
                              "Family Meeting" banner shown to parents
```

- Kids always have an active week to use; the app is never blocked
- A week in `pending_review` is locked — no ticking allowed
- Parent can have multiple weeks in `pending_review` (if they miss a family meeting); each is closed separately

---

### 7.2 Dashboard

**Family blurb** — top of page, regenerated every 6h, one AI call per TTL:
> *"The household is running at 68% capacity this week. Pet Care is holding strong — the recycling bin has been suspiciously quiet."*

**Child card** (one per child, sorted by current points descending):
```
┌────────────────────────────────────┐
│  [Avatar]  Emily           🔥 5    │  ← streak
│  ⭐ 23 pts this week               │
│  💰 $44.00 total earned            │
│  "On fire this week — 23 tasks     │  ← per-child AI blurb
│   done and still one day to go!"   │
│                                    │
│  🏅 "The Recycling Queen"          │  ← most recent badge
│  🏅 "Master of Lunchboxes"         │
│  🏅 "The Pet Whisperer"            │
│  [▼ All badges (12)]               │
└────────────────────────────────────┘
```

Tapping a child card navigates to their chore sheet view.

---

### 7.3 Chore Sheet

**Layout:** Task rows × Day columns (Mon–Sun). Current day column is highlighted.

**Cell states:**
- Empty — no one has completed this task today
- Avatar chips — one per child who completed it (multiple allowed per cell)

**Ticking rules:**
- A child: can tick any cell for today or any prior day in the current week (no future days)
- A parent: can tick any cell for any child, for any day in the current week; can also untick any cell
- Cells in `pending_review` or `closed` weeks: fully read-only for everyone

**Custom task addition** (both roles):
- Name, optional description, select applicable day(s), applicable child(ren) or all
- Appears at the bottom of the grid with a "Custom" pill badge

**Child-specific tasks:** Tasks with `applicable_to: [emily]` render with the child's accent colour as a left-border indicator. Other children can still complete them (trust-based).

**Rules banner** (collapsible, state saved in `localStorage`):
> The chore sheet resets every Monday. Tick tasks as you complete them — on the day or within the same week if you forgot. Be honest: parents review everything at the family meeting.

---

### 7.4 Week History

- Accessible via `< Prev` / `Next >` week navigation on the chore sheet
- `pending_review` and `closed` weeks are fully read-only
- Closed weeks display the AI summary and badge inline below the grid

---

### 7.5 Week Close (Parent Only)

Triggered via the "Family Meeting" banner:

1. **Summary view** — per child: list of completed tasks, point total, streak
2. **Award panel** — per child: amount field (pre-filled with default), `Awarded: Yes / No` toggle, optional notes
3. **Generate & Close button** — triggers:
   - AI text summary per child (stored permanently in `ai_summaries`)
   - AI badge title per child (stored permanently)
   - AI badge image per child (downloaded from CDN, saved to `/data/badges/{week_id}_{child_id}.png`)
   - `week_awards` and `earnings_ledger` records written
   - Week status → `closed`

---

### 7.6 Wishlist

**Item lifecycle:**
```
Added → [🔒 cooldown 72h] → [✅ Ready to Buy] → [⚠️ Expiring soon < 48h] → Auto-removed
```

**"Buy it Twice" indicator** (shown only if `price` is set):
- Green: `balance ≥ 2 × price`
- Red: insufficient balance

**Permissions:**
- Child: add item, remove own items only
- Parent: remove any item
- Items auto-expire at `expires_at` (soft-deleted, kept in DB)

**Rules banner** (collapsible):
> **Rule 1 — "Buy it Twice":** You can only buy an item if you have enough to buy two of them.  
> **Rule 2 — 72-Hour Cooldown:** Wait 3 full days before buying. If you still want it, it's worth it.

---

### 7.7 Streaks

- Streak = consecutive calendar days with ≥1 task completion
- Calculated at query time from `task_completions` across all weeks
- Resets if a day passes with zero completions (checked against closed weeks)
- Displayed as 🔥 N on dashboard and chore sheet header

---

## 8. AI Features

| Feature | Trigger | Model | Stored | TTL |
|---|---|---|---|---|
| Family dashboard blurb | Page load if cache stale | `gpt-4o-mini` | `ai_progress_cache` (`__family__`) | 6h |
| Per-child progress blurb | Page load if cache stale | `gpt-4o-mini` | `ai_progress_cache` | 6h |
| Week-end summary per child | Week auto-lock (Sunday) | `gpt-4o-mini` | `ai_summaries` | Permanent |
| Badge title per child | Week close (parent action) | `gpt-4o-mini` | `ai_summaries` | Permanent |
| Badge image per child | Week close (parent action) | `dall-e-3` via OpenRouter | `/data/badges/` | Permanent |

**Badge image note:** The backend downloads and stores the image from the CDN immediately at generation — do not store CDN URLs (they expire).

**Cost estimate:** ~2 children × 1 week × (2 text + 1 image) ≈ $0.10–$0.15/week.

---

## 9. UI/UX Design Direction

### Child-facing screens (Dashboard, Chore Sheet, Wishlist)
- Bright, saturated palette — not a corporate app
- Per-child accent colour used for their completions, card borders, badge frames
- Task completion: checkbox bounce + confetti burst (`canvas-confetti`)
- Badge hover: shimmer animation
- Streak fire icon pulse animation
- Smooth page transitions (Motion library)
- Large tap targets (mobile-first — kids use tablets/phones)

### Parent-facing screens (Week Close)
- Clean, functional, minimal colour
- Data-dense but scannable
- No decorative animations

### Both
- Rules banners on Chore Sheet and Wishlist: prominent, collapsible
- Responsive: phone, tablet, and desktop

---

## 10. PWA Configuration

- Manifest: name, icons, theme colour
- Offline cache: dashboard + current chore sheet (stale-while-revalidate)
- Service worker via `vite-plugin-pwa` (Workbox)
- Install to home screen prompt on first visit

---

## 11. In-App Notifications (v1)

| Trigger | Who | Location |
|---|---|---|
| Week in `pending_review` | Parents | Sticky banner, every page |
| Multiple weeks pending | Parents | Banner with count |
| Wishlist cooldown expired | Item owner | Badge on nav + item card |
| Wishlist item expiring soon (< 48h) | Item owner | Warning on item card |

---

## 12. Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.23+, `chi` router |
| Database | SQLite via `modernc.org/sqlite` |
| Auth | `golang-jwt/jwt` + CF Access JWT verification |
| AI | OpenRouter (OpenAI-compatible) |
| Frontend | React 19 + TypeScript + Vite 6 |
| Styling | Tailwind CSS 4 |
| Data fetching | TanStack Query v5 |
| Routing | React Router v7 |
| Animations | Motion + `canvas-confetti` |
| PWA | `vite-plugin-pwa` (Workbox) |
| Container | Docker multi-stage + `docker-compose` |
| Registry | GitHub Container Registry (`ghcr.io`) |
| CI/CD | GitHub Actions |

---

## 13. Implementation Phases

| Phase | Focus | Key Deliverables |
|---|---|---|
| 1 | Foundation | Go scaffold, auth, config, SQLite + migrations, React+Vite scaffold, Docker build |
| 2 | Chore Sheet | Week CRUD, task completions API, chore grid UI, role-based ticking |
| 3 | Dashboard & Gamification | Points, streaks, earnings, child cards, week navigator, AI blurbs |
| 4 | Week Close & AI | State machine, auto-lock cron, parent close UI, OpenRouter integration, badges |
| 5 | Wishlist | Wishlist CRUD, cooldown/expiry logic, "buy it twice" indicator, UI |
| 6 | PWA & Polish | PWA setup, animations, responsive pass, accessibility |
| 7 | CI/CD & Deployment | GitHub Actions, ghcr.io push, SSH deploy to SBC |

---

## Appendix A: Database Schema

See `backend/internal/db/migrations/`.

## Appendix B: Docker Compose

See `docker-compose.yml` at repository root.
