.PHONY: up down dev-backend dev-frontend build prod-build prod-up prod-down backup lint

up:
	docker compose up -d

down:
	docker compose down

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

build:
	cd backend && go build ./...
	cd frontend && npm run build

prod-build:
	docker compose -f docker-compose.prod.yml build

prod-up:
	docker compose -f docker-compose.prod.yml up -d

prod-down:
	docker compose -f docker-compose.prod.yml down

backup:
	./scripts/backup.sh

lint:
	cd backend && go vet ./...
	cd frontend && npx tsc --noEmit
