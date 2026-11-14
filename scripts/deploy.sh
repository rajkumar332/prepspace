#!/bin/bash
set -euo pipefail

cd "$(dirname "$0")/.."

echo "Pulling latest changes..."
git pull

echo "Running database backup before deploy..."
./scripts/backup.sh

echo "Building and restarting services..."
docker compose -f docker-compose.prod.yml build --no-cache
docker compose -f docker-compose.prod.yml up -d

echo "Deploy complete."
docker compose -f docker-compose.prod.yml ps
