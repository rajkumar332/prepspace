#!/bin/bash
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-./backups}"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
DB_URL="${DATABASE_URL:-postgres://prepspace:prepspace@localhost:5432/prepspace}"
BACKUP_FILE="${BACKUP_DIR}/prepspace_${TIMESTAMP}.sql.gz"

mkdir -p "$BACKUP_DIR"

echo "Starting backup: $BACKUP_FILE"
pg_dump "$DB_URL" | gzip > "$BACKUP_FILE"
echo "Backup complete: $BACKUP_FILE"

# Keep last 30 backups
find "$BACKUP_DIR" -name "prepspace_*.sql.gz" -type f | sort -r | tail -n +31 | xargs -r rm
echo "Old backups pruned"
