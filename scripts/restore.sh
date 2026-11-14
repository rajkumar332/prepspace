#!/bin/bash
set -euo pipefail

BACKUP_FILE="${1:?Usage: restore.sh <backup_file>}"
DB_URL="${DATABASE_URL:-postgres://prepspace:prepspace@localhost:5432/prepspace}"

echo "Restoring from: $BACKUP_FILE"
gunzip -c "$BACKUP_FILE" | psql "$DB_URL"
echo "Restore complete"
