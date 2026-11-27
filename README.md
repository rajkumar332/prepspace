# PrepSpace

Personal preparation and knowledge management platform.
Get a view here https://prepspace.vercel.app/

## Stack

- **Frontend**: React 18 + Vite + TypeScript + Tailwind CSS v4 + Zustand + TanStack Query + dnd-kit + Tiptap
- **Backend**: Go 1.22 + Chi + pgx v5 + golang-migrate
- **Database**: PostgreSQL 16

## Quick Start (Development)

### Prerequisites

- Docker + Docker Compose
- Go 1.22+
- Node.js 20+

### Setup

```bash
# 1. Start PostgreSQL (and pgAdmin at http://localhost:5050)
make up

# 2. Configure backend
cp backend/.env.example backend/.env

# 3. Start backend (auto-runs migrations on startup)
make dev-backend

# 4. Start frontend (in a second terminal)
make dev-frontend
```

Open http://localhost:5173

pgAdmin is available at http://localhost:5050 (admin@prepspace.local / admin).

## Production Deploy

```bash
# 1. Configure environment (edit with real secrets)
cp .env.prod.example .env.prod

# 2. Update Caddyfile with your domain
# 3. Build and start
make prod-build
make prod-up
```

HTTPS is handled automatically by Caddy.

## API Endpoints

### Auth
- `POST /api/auth/register` — `{email, password, displayName}`
- `POST /api/auth/login` — `{email, password}`
- `POST /api/auth/logout`

### Workspaces
- `GET  /api/workspaces`
- `POST /api/workspaces` — `{name, description}`
- `GET  /api/workspaces/{id}`
- `PUT  /api/workspaces/{id}`
- `DELETE /api/workspaces/{id}`

### Sections
- `GET  /api/workspaces/{wsId}/sections`
- `POST /api/workspaces/{wsId}/sections`
- `POST /api/workspaces/{wsId}/sections/reorder`
- `PUT  /api/workspaces/{wsId}/sections/{id}`
- `DELETE /api/workspaces/{wsId}/sections/{id}`

### Tiles
- `GET  /api/workspaces/{wsId}/tiles`
- `POST /api/workspaces/{wsId}/tiles`
- `POST /api/workspaces/{wsId}/tiles/reorder`
- `GET  /api/workspaces/{wsId}/tiles/{id}`
- `PUT  /api/workspaces/{wsId}/tiles/{id}`
- `DELETE /api/workspaces/{wsId}/tiles/{id}`
- `POST /api/workspaces/{wsId}/tiles/{id}/move`

### Content (per tile)
- Notes: `/api/workspaces/{wsId}/tiles/{tileId}/notes`
- References: `/api/workspaces/{wsId}/tiles/{tileId}/references`
- Tasks: `/api/workspaces/{wsId}/tiles/{tileId}/tasks`
- Coding Questions: `/api/workspaces/{wsId}/tiles/{tileId}/coding`
- Attachments: `/api/workspaces/{wsId}/tiles/{tileId}/attachments`

### Search & Progress
- `GET /api/search?q=...`
- `GET /api/progress`
- `GET /api/progress/recent`

## Database Backup

```bash
make backup
# or directly:
./scripts/backup.sh
```

Keeps the last 30 backups in `./backups/`. Restore with:

```bash
./scripts/restore.sh backups/prepspace_20240101_120000.sql.gz
```

## Project Structure

```
prepspace/
├── backend/
│   ├── cmd/server/main.go       # entrypoint
│   ├── internal/
│   │   ├── config/              # env config
│   │   ├── db/                  # connection + migrate
│   │   ├── db/generated/        # models + query functions
│   │   ├── handler/             # HTTP handlers
│   │   └── middleware/          # auth middleware
│   ├── migrations_embed/        # embedded migration files
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/                 # typed API clients
│   │   ├── components/          # shared components
│   │   ├── pages/               # route pages
│   │   └── store/               # Zustand auth store
│   ├── Dockerfile
│   └── nginx.conf
├── scripts/
│   ├── backup.sh
│   ├── restore.sh
│   └── deploy.sh
├── docker-compose.yml           # dev
├── docker-compose.prod.yml      # production
├── Caddyfile                    # reverse proxy + HTTPS
└── Makefile
```
