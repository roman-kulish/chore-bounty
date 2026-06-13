# ChoreBounty

Family chore tracker and financial education web app. Kids complete weekly chore sheets, earn points, and manage wishlists. Parents close weeks, set awards, and view AI-generated summaries and badges.

## Stack

- **Backend:** Go 1.23+ · chi · SQLite (`modernc.org/sqlite`)
- **Frontend:** React 19 · TypeScript · Vite 6 · Tailwind CSS 4 · TanStack Query v5
- **Auth:** Cloudflare ZeroTrust (CF Access JWT)
- **AI:** OpenRouter (gpt-4o-mini + dall-e-3)
- **Deploy:** Docker · Cloudflare Tunnel

## Quick Start (Development)

### Prerequisites

- Go 1.23+
- Node.js 20+
- Docker (for full-stack run)

### Backend

```bash
cd backend
cp ../config.example.yaml ../config.yaml   # edit with your family's details
go run ./cmd/server
# → http://localhost:8080
```

Pass `X-Debug-Email: you@example.com` to bypass CF Access auth in development.

### Frontend

```bash
cd frontend
npm install
npm run dev
# → http://localhost:5173 (proxies /api to :8080)
```

### Full Stack (Docker)

```bash
cp .env.example .env          # fill in secrets
cp config.example.yaml config.yaml
docker compose up --build
# → http://localhost:8080
```

## Configuration

All family configuration (children, parents, task templates) lives in `config.yaml`.
See `config.example.yaml` for the full annotated schema.

No admin UI in v1 — edit the YAML file and restart the server.

## Data

SQLite database and generated badge images are stored in `./data/` (volume-mounted in Docker):

```
data/
  db/chore-bounty.sqlite
  badges/
  avatars/
```

Back up by copying `./data/`.

## Deployment (SBC via Cloudflare Tunnel)

See `docker-compose.yml` and `.github/workflows/deploy.yml`.

Secrets required in GitHub repository settings:

| Secret | Description |
|---|---|
| `SSH_HOST` | SBC hostname or IP |
| `SSH_USER` | SSH username |
| `SSH_PRIVATE_KEY` | Private key for deploy user |
| `SSH_DEPLOY_PATH` | Path to docker-compose on SBC |
| `OPENROUTER_API_KEY` | OpenRouter API key |
| `CF_ACCESS_TEAM_DOMAIN` | e.g. `yourteam.cloudflareaccess.com` |
| `CF_ACCESS_AUD` | CF Access audience tag |

## Project Docs

- [Product Requirements (PRD)](docs/PRD.md)

## License

MIT
