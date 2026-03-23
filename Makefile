.PHONY: dev dev-infra dev-api dev-web build test lint clean setup

# --- Setup ---
setup:
	@echo "Starting infrastructure..."
	docker compose -f deploy/docker/docker-compose.yml up -d
	@echo "Installing frontend dependencies..."
	pnpm install
	@echo "Running database migrations..."
	cd apps/api && make migrate-up
	@echo "Setup complete. Run 'make dev' to start development."

# --- Development ---
dev-infra:
	docker compose -f deploy/docker/docker-compose.yml up -d

dev-api:
	cd apps/api && make dev

dev-web:
	pnpm --filter @arenaforge/web dev

dev: dev-infra
	@echo "Starting API and Web in parallel..."
	$(MAKE) dev-api & $(MAKE) dev-web & wait

# --- Build ---
build:
	cd apps/api && make build
	pnpm --filter @arenaforge/web build

# --- Test ---
test:
	cd apps/api && make test
	pnpm --filter @arenaforge/web test

# --- Lint ---
lint:
	cd apps/api && make lint
	pnpm --filter @arenaforge/web lint

# --- Clean ---
clean:
	docker compose -f deploy/docker/docker-compose.yml down -v
	cd apps/api && make clean
	pnpm --filter @arenaforge/web clean
