#!/usr/bin/env bash
set -euo pipefail

echo "==> ArenaForge — One-command dev setup"

# Check prerequisites
command -v go    >/dev/null 2>&1 || { echo "go is required but not installed."; exit 1; }
command -v node  >/dev/null 2>&1 || { echo "node is required but not installed."; exit 1; }
command -v pnpm  >/dev/null 2>&1 || { echo "pnpm is required. Run: npm i -g pnpm"; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "docker is required but not installed."; exit 1; }

# Copy env if not exists
if [ ! -f .env ]; then
  cp .env.example .env
  echo "==> Created .env from .env.example. Edit it before continuing."
fi

# Start infrastructure
echo "==> Starting Docker infrastructure..."
docker compose -f deploy/docker/docker-compose.yml up -d

# Wait for Postgres to be ready
echo "==> Waiting for PostgreSQL..."
until docker compose -f deploy/docker/docker-compose.yml exec postgres pg_isready -U arenaforge >/dev/null 2>&1; do
  sleep 1
done

# Frontend dependencies
echo "==> Installing frontend dependencies..."
pnpm install

# Go dependencies
echo "==> Tidying Go modules..."
cd apps/api && go mod tidy && cd ../..

echo ""
echo "==> Setup complete!"
echo "    Run 'make dev-api' in one terminal"
echo "    Run 'make dev-web' in another terminal"
echo "    Or run 'make dev' to start both"
