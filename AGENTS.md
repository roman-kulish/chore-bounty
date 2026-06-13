# ChoreBounty — Agent Briefing

This file is loaded by all OpenCode agents as shared project context.

## Project

Family chore tracker and financial education web app. Kids complete weekly
chore sheets, earn points, manage wishlists. Parents close weeks, set awards,
and view AI-generated summaries. Full spec: `docs/PRD.md`.

**Repository:** https://github.com/roman-kulish/chore-bounty  
**Owner:** roman-kulish

---

## Architecture

| Layer | Stack |
|---|---|
| Backend | Go 1.23+, `chi` router, `modernc.org/sqlite` (pure Go), custom migration runner |
| Frontend | React 19 + TypeScript, Vite 6, Tailwind CSS 4, TanStack Query v5, React Router v7 |
| Animations | Motion (Framer Motion successor) + `canvas-confetti` |
| Auth | Cloudflare ZeroTrust — CF Access JWT verified by backend, session context injected |
| AI | OpenRouter API (OpenAI-compatible), `gpt-4o-mini` text, `dall-e-3` images |
| Deploy | Single Docker container, SQLite on volume mount, served via Cloudflare tunnel |
| CI/CD | GitHub Actions → ghcr.io → SSH deploy to SBC |

---

## Repository Layout

```
backend/
  cmd/server/main.go              entry point — loads config, opens DB, starts server
  internal/
    config/config.go              YAML loader, user lookup by email, role resolution
    db/db.go                      SQLite open + embedded migration runner
    db/migrations/                001_initial.sql, 002_indexes.sql
    auth/middleware.go            CF Access JWT verify, user context injection, RequireParent
    api/router.go                 chi router setup, route registration
    api/handlers.go               HTTP handlers (stubbed, filled per phase)
    ai/client.go                  OpenRouter client (OpenAI SDK with custom base URL)
    scheduler/scheduler.go        cron: Sunday auto-lock, wishlist expiry cleanup

frontend/
  src/
    pages/                        Dashboard, ChoreSheet, Wishlist, WeekClose
    components/                   ChildCard, TaskCell, BadgeTile, WishlistItem, RulesBanner
    hooks/                        useAuth, useWeek, useWishlist
    lib/api.ts                    typed fetch client — { data: T } | { error: string }
    lib/theme.ts                  child colour utilities
  public/                         PWA icons, manifest

docs/PRD.md                       full product requirements document
config.example.yaml               annotated configuration reference
docker-compose.yml                production deployment skeleton
.github/workflows/                test.yml (PR), deploy.yml (main push)
```

---

## Domain Concepts

| Concept | Description |
|---|---|
| **Week** | Mon–Sun period. States: `active → pending_review → closed` |
| **Task Template** | Recurring task defined in `config.yaml` |
| **Week Task** | Instance of a template (or custom) stamped for a specific week |
| **Task Completion** | One child completing one task on one day — UNIQUE per (week_task, child, day) |
| **Week Award** | Parent decision per child: amount (REAL) + awarded (0\|1) |
| **AI Summary** | Permanent per-child record: summary text + badge title + badge image path |
| **AI Progress Cache** | Ephemeral blurb per child (email) or family (`__family__`), TTL 6h |
| **Wishlist Item** | cooldown_expires_at = added_at + 72h; expires_at = added_at + 10 days |
| **Balance** | `config.initial_balance + SUM(earnings_ledger WHERE awarded=1)` — runtime calc |
| **Streak** | Consecutive days with ≥1 completion; calculated at query time |

---

## Roles & Permissions

| Action | Parent | Child |
|---|---|---|
| Tick task for self | ✓ | ✓ (current week, today or past days only) |
| Tick task for another child | ✓ | ✗ |
| Untick any completion | ✓ | ✗ (own only, current week) |
| Add custom task | ✓ | ✓ |
| Close week / set awards | ✓ | ✗ |
| Remove wishlist item | ✓ (any) | ✓ (own only) |

---

## API Conventions

- All endpoints under `/api/`
- Auth: CF Access JWT → session context. `RequireParent` middleware for parent routes.
- Success: `{ "data": <T> }`
- Error: `{ "error": "<message>" }`
- Dates: ISO 8601 strings
- Day values: `"mon"` | `"tue"` | `"wed"` | `"thu"` | `"fri"` | `"sat"` | `"sun"`

---

## Coding Conventions

### Go
- Idiomatic Go: errors wrapped with `fmt.Errorf("context: %w", err)`
- No global mutable state — dependencies injected via function parameters
- Table-driven tests with `t.Run`
- `slog` for structured logging
- DB queries use `database/sql` directly (no ORM)

### TypeScript / React
- Strict TypeScript (`"strict": true`)
- Named exports for components and hooks
- Co-located types (no separate `types/` directory for component types)
- TanStack Query for all server state — no manual fetch in components
- `api.ts` is the single point of contact with the backend

### Tailwind CSS v4
- Configuration is CSS-based (`@import "tailwindcss"` in `src/index.css`)
- No `tailwind.config.ts` needed (v4 uses `@tailwindcss/vite` plugin)
- Per-child accent colours injected as CSS custom properties

---

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `APP_CONFIG` | No | Path to config.yaml (default: `config.yaml`) |
| `APP_DATA_DIR` | No | Data directory for DB, badges, avatars (default: `./data`) |
| `OPENROUTER_API_KEY` | Yes | OpenRouter API key |
| `CF_ACCESS_TEAM_DOMAIN` | Yes (prod) | e.g. `yourteam.cloudflareaccess.com` |
| `CF_ACCESS_AUD` | Yes (prod) | CF Access application audience tag |

In development, leave `CF_ACCESS_AUD` empty and pass `X-Debug-Email` header to
bypass CF Access auth.
