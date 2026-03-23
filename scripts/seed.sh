#!/usr/bin/env bash
set -euo pipefail

echo "==> Seeding ArenaForge database..."

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-arenaforge}"
DB_NAME="${DB_NAME:-arenaforge}"
DB_PASSWORD="${DB_PASSWORD:-arenaforge_dev}"

export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" <<'SQL'

-- Insert default tenant
INSERT INTO tenants (id, name, slug, created_at, updated_at)
VALUES (
  'a0000000-0000-0000-0000-000000000001',
  'ArenaForge Demo',
  'demo',
  NOW(), NOW()
) ON CONFLICT DO NOTHING;

-- Insert a sample game
INSERT INTO games (id, tenant_id, name, description, genre, created_at, updated_at)
VALUES (
  'b0000000-0000-0000-0000-000000000001',
  'a0000000-0000-0000-0000-000000000001',
  'Sample Browser Game',
  'A WebGL game for demo purposes',
  'action',
  NOW(), NOW()
) ON CONFLICT DO NOTHING;

SQL

echo "==> Seed complete."
