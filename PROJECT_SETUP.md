# ArenaForge Platform — Project Setup & Development Guide

## Table of Contents

- [1. Prerequisites](#1-prerequisites)
- [2. Monorepo Structure](#2-monorepo-structure)
- [3. Initial Setup](#3-initial-setup)
- [4. Backend Architecture (Go)](#4-backend-architecture-go)
- [5. Frontend Architecture (React)](#5-frontend-architecture-react)
- [6. Multi-Tenancy](#6-multi-tenancy)
- [7. Database Agnostic Layer](#7-database-agnostic-layer)
- [8. Dependency Injection](#8-dependency-injection)
- [9. Cloud-Native Configuration](#9-cloud-native-configuration)
- [10. Development Workflow](#10-development-workflow)
- [11. Architecture Decision Records](#11-architecture-decision-records)

---

## 1. Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.22+ | Backend runtime |
| Node.js | 20 LTS+ | Frontend tooling |
| pnpm | 9+ | Package manager (fast, disk-efficient, monorepo-native) |
| Docker | 24+ | Containerized local development |
| Docker Compose | 2.20+ | Multi-service orchestration |
| PostgreSQL | 16+ | Default database (swappable) |
| Redis | 7+ | Cache, leaderboards, pub/sub |
| Make | Any | Task runner |
| golangci-lint | Latest | Go linter |
| sqlc | Latest | Type-safe SQL code generation |

```bash
# Verify installations
go version        # go1.22+
node -v           # v20+
pnpm -v           # 9+
docker --version  # 24+
```

---

## 2. Monorepo Structure

```
arenaforge/
├── .github/                        # CI/CD (planned later)
│   └── workflows/
├── apps/
│   ├── web/                        # React frontend (Vite + TypeScript)
│   │   ├── public/
│   │   ├── src/
│   │   │   ├── app/                # App shell, router, providers
│   │   │   │   ├── App.tsx
│   │   │   │   ├── Router.tsx
│   │   │   │   └── providers/
│   │   │   │       ├── AuthProvider.tsx
│   │   │   │       ├── TenantProvider.tsx
│   │   │   │       └── ThemeProvider.tsx
│   │   │   ├── features/           # Feature-based modules (Clean Architecture)
│   │   │   │   ├── auth/
│   │   │   │   │   ├── components/
│   │   │   │   │   ├── hooks/
│   │   │   │   │   ├── services/
│   │   │   │   │   ├── types/
│   │   │   │   │   └── index.ts
│   │   │   │   ├── tournaments/
│   │   │   │   │   ├── components/
│   │   │   │   │   │   ├── TournamentCard.tsx
│   │   │   │   │   │   ├── TournamentBracket.tsx
│   │   │   │   │   │   ├── TournamentList.tsx
│   │   │   │   │   │   └── CreateTournamentForm.tsx
│   │   │   │   │   ├── hooks/
│   │   │   │   │   │   ├── useTournaments.ts
│   │   │   │   │   │   └── useBracket.ts
│   │   │   │   │   ├── services/
│   │   │   │   │   │   └── tournamentApi.ts
│   │   │   │   │   ├── types/
│   │   │   │   │   │   └── tournament.ts
│   │   │   │   │   └── index.ts
│   │   │   │   ├── games/
│   │   │   │   │   ├── components/
│   │   │   │   │   ├── hooks/
│   │   │   │   │   ├── services/
│   │   │   │   │   ├── types/
│   │   │   │   │   └── index.ts
│   │   │   │   ├── leaderboard/
│   │   │   │   ├── teams/
│   │   │   │   ├── jams/
│   │   │   │   ├── admin/
│   │   │   │   └── player/
│   │   │   ├── shared/              # Shared UI primitives and utilities
│   │   │   │   ├── components/
│   │   │   │   │   ├── ui/          # Base UI kit (wraps MUI)
│   │   │   │   │   │   ├── Button.tsx
│   │   │   │   │   │   ├── Card.tsx
│   │   │   │   │   │   ├── DataTable.tsx
│   │   │   │   │   │   ├── Modal.tsx
│   │   │   │   │   │   ├── TextField.tsx
│   │   │   │   │   │   └── index.ts
│   │   │   │   │   └── layout/
│   │   │   │   │       ├── AppShell.tsx
│   │   │   │   │       ├── Sidebar.tsx
│   │   │   │   │       ├── TopBar.tsx
│   │   │   │   │       └── ResponsiveContainer.tsx
│   │   │   │   ├── hooks/
│   │   │   │   │   ├── useMediaQuery.ts
│   │   │   │   │   ├── useDebounce.ts
│   │   │   │   │   └── useWebSocket.ts
│   │   │   │   ├── services/
│   │   │   │   │   ├── httpClient.ts  # Axios/fetch abstraction
│   │   │   │   │   └── wsClient.ts    # WebSocket abstraction
│   │   │   │   ├── utils/
│   │   │   │   │   ├── formatters.ts
│   │   │   │   │   └── validators.ts
│   │   │   │   └── types/
│   │   │   │       ├── api.ts
│   │   │   │       └── common.ts
│   │   │   ├── theme/
│   │   │   │   ├── index.ts           # MUI theme creation
│   │   │   │   ├── palette.ts         # Color tokens (overridable per tenant)
│   │   │   │   ├── typography.ts
│   │   │   │   ├── breakpoints.ts     # Responsive breakpoints
│   │   │   │   └── overrides.ts       # Component-level style overrides
│   │   │   └── main.tsx
│   │   ├── index.html
│   │   ├── vite.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   └── api/                         # Go backend
│       ├── cmd/
│       │   └── server/
│       │       └── main.go           # Entry point — wires DI, starts server
│       ├── internal/
│       │   ├── domain/               # LAYER 1: Enterprise Business Rules (innermost)
│       │   │   ├── entity/
│       │   │   │   ├── tenant.go
│       │   │   │   ├── game.go
│       │   │   │   ├── player.go
│       │   │   │   ├── team.go
│       │   │   │   ├── tournament.go
│       │   │   │   ├── match.go
│       │   │   │   ├── leaderboard.go
│       │   │   │   └── jam.go
│       │   │   ├── valueobject/
│       │   │   │   ├── tenant_id.go
│       │   │   │   ├── email.go
│       │   │   │   ├── score.go
│       │   │   │   └── bracket.go
│       │   │   └── event/            # Domain events
│       │   │       ├── tournament_created.go
│       │   │       ├── match_completed.go
│       │   │       ├── score_submitted.go
│       │   │       └── jam_submitted.go
│       │   │
│       │   ├── usecase/              # LAYER 2: Application Business Rules
│       │   │   ├── tournament/
│       │   │   │   ├── create.go
│       │   │   │   ├── join.go
│       │   │   │   ├── submit_score.go
│       │   │   │   ├── advance_bracket.go
│       │   │   │   └── interfaces.go   # Port interfaces for this use case
│       │   │   ├── game/
│       │   │   │   ├── register.go
│       │   │   │   ├── upload_build.go
│       │   │   │   └── interfaces.go
│       │   │   ├── leaderboard/
│       │   │   │   ├── update.go
│       │   │   │   ├── query.go
│       │   │   │   └── interfaces.go
│       │   │   ├── jam/
│       │   │   │   ├── create.go
│       │   │   │   ├── submit.go
│       │   │   │   ├── vote.go
│       │   │   │   ├── convert_to_tournament.go
│       │   │   │   └── interfaces.go
│       │   │   ├── auth/
│       │   │   │   ├── login.go
│       │   │   │   ├── register.go
│       │   │   │   └── interfaces.go
│       │   │   └── tenant/
│       │   │       ├── create.go
│       │   │       ├── configure.go
│       │   │       └── interfaces.go
│       │   │
│       │   ├── port/                 # LAYER 2.5: Port interfaces (driven / driving)
│       │   │   ├── repository/       # Driven ports — data access contracts
│       │   │   │   ├── tenant_repo.go
│       │   │   │   ├── game_repo.go
│       │   │   │   ├── player_repo.go
│       │   │   │   ├── tournament_repo.go
│       │   │   │   ├── match_repo.go
│       │   │   │   ├── leaderboard_repo.go
│       │   │   │   ├── jam_repo.go
│       │   │   │   └── unit_of_work.go  # Transaction boundary interface
│       │   │   ├── service/          # Driven ports — external services
│       │   │   │   ├── auth_service.go
│       │   │   │   ├── payment_service.go
│       │   │   │   ├── storage_service.go
│       │   │   │   ├── event_bus.go
│       │   │   │   ├── cache_service.go
│       │   │   │   └── notification_service.go
│       │   │   └── driving/          # Driving ports — inbound
│       │   │       └── handler.go    # HTTP/WS handler interfaces (optional)
│       │   │
│       │   ├── adapter/              # LAYER 3: Interface Adapters
│       │   │   ├── http/             # Driving adapter — REST API
│       │   │   │   ├── router.go
│       │   │   │   ├── middleware/
│       │   │   │   │   ├── auth.go
│       │   │   │   │   ├── tenant.go       # Tenant resolution from header/subdomain
│       │   │   │   │   ├── ratelimit.go
│       │   │   │   │   ├── cors.go
│       │   │   │   │   ├── logging.go
│       │   │   │   │   └── recovery.go
│       │   │   │   ├── handler/
│       │   │   │   │   ├── tournament_handler.go
│       │   │   │   │   ├── game_handler.go
│       │   │   │   │   ├── leaderboard_handler.go
│       │   │   │   │   ├── jam_handler.go
│       │   │   │   │   ├── auth_handler.go
│       │   │   │   │   ├── tenant_handler.go
│       │   │   │   │   └── health_handler.go
│       │   │   │   ├── dto/
│       │   │   │   │   ├── request/
│       │   │   │   │   │   ├── tournament.go
│       │   │   │   │   │   ├── game.go
│       │   │   │   │   │   └── jam.go
│       │   │   │   │   └── response/
│       │   │   │   │       ├── tournament.go
│       │   │   │   │       ├── game.go
│       │   │   │   │       └── error.go
│       │   │   │   └── mapper/       # DTO <-> Entity mappers
│       │   │   │       ├── tournament_mapper.go
│       │   │   │       └── game_mapper.go
│       │   │   ├── ws/               # Driving adapter — WebSocket
│       │   │   │   ├── hub.go
│       │   │   │   ├── client.go
│       │   │   │   ├── handler.go
│       │   │   │   └── message.go
│       │   │   ├── persistence/      # Driven adapter — database (DB-AGNOSTIC)
│       │   │   │   ├── dialect/      # Database dialect abstraction
│       │   │   │   │   ├── dialect.go       # Interface
│       │   │   │   │   ├── postgres.go
│       │   │   │   │   ├── mysql.go
│       │   │   │   │   └── sqlite.go        # For testing / lightweight deploy
│       │   │   │   ├── repository/
│       │   │   │   │   ├── tenant_repo_impl.go
│       │   │   │   │   ├── game_repo_impl.go
│       │   │   │   │   ├── player_repo_impl.go
│       │   │   │   │   ├── tournament_repo_impl.go
│       │   │   │   │   ├── match_repo_impl.go
│       │   │   │   │   ├── leaderboard_repo_impl.go
│       │   │   │   │   └── jam_repo_impl.go
│       │   │   │   ├── migration/
│       │   │   │   │   ├── migrator.go
│       │   │   │   │   └── migrations/
│       │   │   │   │       ├── 001_create_tenants.sql
│       │   │   │   │       ├── 002_create_games.sql
│       │   │   │   │       ├── 003_create_players.sql
│       │   │   │   │       ├── 004_create_tournaments.sql
│       │   │   │   │       ├── 005_create_matches.sql
│       │   │   │   │       ├── 006_create_leaderboards.sql
│       │   │   │   │       └── 007_create_jams.sql
│       │   │   │   └── query/        # Raw SQL templates (dialect-aware)
│       │   │   │       ├── tenant_queries.go
│       │   │   │       ├── tournament_queries.go
│       │   │   │       └── game_queries.go
│       │   │   ├── cache/            # Driven adapter — Redis
│       │   │   │   ├── redis_cache.go
│       │   │   │   └── leaderboard_cache.go
│       │   │   ├── storage/          # Driven adapter — Object storage (S3/MinIO)
│       │   │   │   ├── s3_storage.go
│       │   │   │   └── local_storage.go
│       │   │   ├── payment/          # Driven adapter — Payment gateways
│       │   │   │   ├── razorpay.go
│       │   │   │   └── stripe.go
│       │   │   ├── auth/             # Driven adapter — Auth provider
│       │   │   │   ├── keycloak.go
│       │   │   │   └── jwt.go
│       │   │   └── event/            # Driven adapter — Event bus
│       │   │       ├── memory_bus.go  # In-process (dev/test)
│       │   │       ├── redis_bus.go   # Redis Pub/Sub
│       │   │       └── nats_bus.go    # NATS (future)
│       │   │
│       │   └── infra/                # LAYER 4: Frameworks & Drivers
│       │       ├── config/
│       │       │   ├── config.go      # Viper-based config loading
│       │       │   └── config.yaml    # Default config (overridable by env)
│       │       ├── di/
│       │       │   └── container.go   # Dependency injection wiring
│       │       ├── server/
│       │       │   └── server.go      # HTTP server setup (Fiber)
│       │       ├── database/
│       │       │   └── connection.go  # DB connection factory (dialect-aware)
│       │       ├── logger/
│       │       │   └── logger.go      # Zerolog wrapper
│       │       ├── telemetry/
│       │       │   └── otel.go        # OpenTelemetry setup
│       │       └── health/
│       │           └── checker.go     # Liveness + readiness probes
│       │
│       ├── pkg/                       # Shared public packages (safe for SDK reuse)
│       │   ├── apierror/
│       │   │   └── errors.go          # Structured API error types
│       │   ├── pagination/
│       │   │   └── pagination.go      # Cursor + offset pagination
│       │   ├── validator/
│       │   │   └── validator.go       # Struct validation helpers
│       │   └── tenant/
│       │       └── context.go         # Tenant context helpers
│       │
│       ├── go.mod
│       ├── go.sum
│       └── Makefile
│
├── packages/                          # Shared packages (monorepo)
│   └── sdk/                           # @arenaforge/sdk — Score Reporting SDK
│       ├── src/
│       │   ├── index.ts
│       │   ├── reporter.ts
│       │   ├── session.ts
│       │   └── types.ts
│       ├── package.json
│       └── tsconfig.json
│
├── deploy/                            # Deployment manifests
│   ├── docker/
│   │   ├── Dockerfile.api             # Multi-stage Go build
│   │   ├── Dockerfile.web             # Multi-stage React build (nginx)
│   │   └── docker-compose.yml         # Local development stack
│   └── k8s/                           # Kubernetes manifests (planned)
│       └── README.md
│
├── scripts/                           # Developer tooling
│   ├── setup.sh                       # One-command dev setup
│   ├── seed.sh                        # Database seeding
│   └── generate.sh                    # Code generation (sqlc, OpenAPI)
│
├── docs/                              # Architecture documentation
│   ├── adr/                           # Architecture Decision Records
│   │   ├── 001-monorepo.md
│   │   ├── 002-clean-architecture.md
│   │   ├── 003-db-agnostic.md
│   │   ├── 004-multi-tenancy.md
│   │   └── 005-di-pattern.md
│   ├── api/                           # OpenAPI specs
│   │   └── openapi.yaml
│   └── architecture.md
│
├── .env.example                       # Environment template
├── .gitignore
├── Makefile                           # Root-level orchestration
├── pnpm-workspace.yaml                # pnpm workspace config
├── package.json                       # Root package.json
└── README.md
```

---

## 3. Initial Setup

### 3.1 Create the Monorepo

```bash
mkdir arenaforge && cd arenaforge
git init

# Root package.json for pnpm workspace
cat > package.json << 'EOF'
{
  "name": "arenaforge",
  "private": true,
  "description": "The competitive layer for browser games",
  "scripts": {
    "dev": "pnpm --parallel -r run dev",
    "dev:web": "pnpm --filter @arenaforge/web dev",
    "dev:api": "cd apps/api && make dev",
    "build": "pnpm --parallel -r run build",
    "lint": "pnpm --parallel -r run lint",
    "test": "pnpm --parallel -r run test",
    "clean": "pnpm --parallel -r run clean"
  },
  "engines": {
    "node": ">=20.0.0",
    "pnpm": ">=9.0.0"
  }
}
EOF

# pnpm workspace config
cat > pnpm-workspace.yaml << 'EOF'
packages:
  - 'apps/web'
  - 'packages/*'
EOF
```

### 3.2 Initialize Go Backend

```bash
mkdir -p apps/api
cd apps/api
go mod init github.com/arenaforge/arenaforge/apps/api

# Install core dependencies
go get github.com/gofiber/fiber/v2@latest
go get github.com/gofiber/fiber/v2/middleware/cors
go get github.com/gofiber/fiber/v2/middleware/logger
go get github.com/gofiber/fiber/v2/middleware/recover
go get github.com/gofiber/contrib/websocket@latest
go get github.com/spf13/viper
go get github.com/rs/zerolog
go get github.com/google/uuid
go get github.com/go-playground/validator/v10
go get github.com/golang-migrate/migrate/v4
go get github.com/redis/go-redis/v9
go get github.com/jmoiron/sqlx           # DB-agnostic SQL (works across drivers)
go get github.com/lib/pq                 # PostgreSQL driver
go get github.com/go-sql-driver/mysql    # MySQL driver (optional, add when needed)
go get github.com/mattn/go-sqlite3       # SQLite driver (for testing)
go get go.opentelemetry.io/otel
go get go.opentelemetry.io/otel/sdk

cd ../..
```

### 3.3 Initialize React Frontend

```bash
cd apps
pnpm create vite web -- --template react-ts
cd web

# Install core dependencies
pnpm add @mui/material @mui/icons-material @emotion/react @emotion/styled
pnpm add react-router-dom@6
pnpm add @tanstack/react-query
pnpm add axios
pnpm add zustand                        # Lightweight state management
pnpm add react-hook-form @hookform/resolvers zod  # Form handling + validation
pnpm add @mui/x-data-grid               # Data tables

# Dev dependencies
pnpm add -D @types/react @types/react-dom
pnpm add -D vitest @testing-library/react @testing-library/jest-dom
pnpm add -D eslint @typescript-eslint/eslint-plugin @typescript-eslint/parser
pnpm add -D prettier

cd ../..
```

### 3.4 Docker Compose for Local Development

```yaml
# deploy/docker/docker-compose.yml
version: "3.9"

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: arenaforge
      POSTGRES_PASSWORD: arenaforge_dev
      POSTGRES_DB: arenaforge
    ports:
      - "5432:5432"
    volumes:
      - pg_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U arenaforge"]
      interval: 5s
      timeout: 3s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s

  minio:
    image: minio/minio:latest
    environment:
      MINIO_ROOT_USER: arenaforge
      MINIO_ROOT_PASSWORD: arenaforge_dev
    ports:
      - "9000:9000"
      - "9001:9001"
    command: server /data --console-address ":9001"
    volumes:
      - minio_data:/data

volumes:
  pg_data:
  redis_data:
  minio_data:
```

### 3.5 Root Makefile

```makefile
# Makefile (root)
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
```

### 3.6 Backend Makefile

```makefile
# apps/api/Makefile
.PHONY: dev build test lint migrate-up migrate-down clean

APP_NAME=arenaforge-api
BUILD_DIR=./bin

dev:
	go run ./cmd/server/main.go

build:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server/main.go

test:
	go test -v -race -cover ./...

lint:
	golangci-lint run ./...

migrate-up:
	go run ./cmd/server/main.go --migrate-up

migrate-down:
	go run ./cmd/server/main.go --migrate-down

clean:
	rm -rf $(BUILD_DIR)
```

### 3.7 Environment Configuration

```bash
# .env.example
# === App ===
APP_ENV=development
APP_PORT=8080
APP_LOG_LEVEL=debug

# === Database ===
DB_DIALECT=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=arenaforge
DB_PASSWORD=arenaforge_dev
DB_NAME=arenaforge
DB_SSL_MODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5

# === Redis ===
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# === Object Storage ===
STORAGE_PROVIDER=minio
STORAGE_ENDPOINT=localhost:9000
STORAGE_ACCESS_KEY=arenaforge
STORAGE_SECRET_KEY=arenaforge_dev
STORAGE_BUCKET=arenaforge-builds
STORAGE_USE_SSL=false

# === Auth ===
AUTH_PROVIDER=jwt
JWT_SECRET=dev-secret-change-in-production
JWT_EXPIRY=24h

# === Multi-Tenancy ===
TENANT_MODE=shared
TENANT_HEADER=X-Tenant-ID
TENANT_DEFAULT=default

# === Frontend ===
VITE_API_URL=http://localhost:8080/api/v1
VITE_WS_URL=ws://localhost:8080/ws
```

---

## 4. Backend Architecture (Go)

### 4.1 Clean Architecture Layers

```
┌─────────────────────────────────────────────────────┐
│                  LAYER 4: INFRA                      │
│  Fiber HTTP, PostgreSQL/MySQL, Redis, S3, Viper      │
│  (Frameworks & Drivers — outermost, replaceable)     │
├─────────────────────────────────────────────────────┤
│                LAYER 3: ADAPTERS                     │
│  HTTP Handlers, WS Handlers, Repo Impls, DTOs        │
│  (Interface Adapters — convert between layers)       │
├─────────────────────────────────────────────────────┤
│               LAYER 2: USE CASES                     │
│  CreateTournament, SubmitScore, ConvertJamToTourney   │
│  (Application Business Rules — orchestration)        │
├─────────────────────────────────────────────────────┤
│                LAYER 1: DOMAIN                       │
│  Entities, Value Objects, Domain Events               │
│  (Enterprise Business Rules — innermost, pure Go)    │
└─────────────────────────────────────────────────────┘

DEPENDENCY RULE: Dependencies point INWARD only.
- Domain knows nothing about use cases, adapters, or infra.
- Use cases know domain but not adapters or infra.
- Adapters know use cases and domain but not infra specifics.
- Infra wires everything together.
```

### 4.2 Entry Point

```go
// apps/api/cmd/server/main.go
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/di"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/server"
)

func main() {
	// Load configuration (Viper: env > yaml > defaults)
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Build dependency container (all wiring happens here)
	container, err := di.NewContainer(cfg)
	if err != nil {
		log.Fatalf("failed to initialize dependencies: %v", err)
	}
	defer container.Close()

	// Run migrations if flag is set
	if len(os.Args) > 1 && os.Args[1] == "--migrate-up" {
		if err := container.Migrator.Up(); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
		log.Println("migrations applied successfully")
		return
	}

	// Start HTTP server
	srv := server.New(cfg, container)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Listen(":" + cfg.App.Port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")
	_ = srv.Shutdown()
}
```

### 4.3 Domain Layer — Entities

```go
// apps/api/internal/domain/entity/tournament.go
package entity

import (
	"time"

	"github.com/google/uuid"
)

type TournamentStatus string

const (
	TournamentStatusDraft     TournamentStatus = "draft"
	TournamentStatusOpen      TournamentStatus = "open"
	TournamentStatusInProgress TournamentStatus = "in_progress"
	TournamentStatusCompleted TournamentStatus = "completed"
	TournamentStatusCancelled TournamentStatus = "cancelled"
)

type BracketType string

const (
	BracketSingleElim BracketType = "single_elimination"
	BracketDoubleElim BracketType = "double_elimination"
	BracketRoundRobin BracketType = "round_robin"
	BracketSwiss      BracketType = "swiss"
)

type Tournament struct {
	ID          uuid.UUID        `json:"id"`
	TenantID    uuid.UUID        `json:"tenant_id"`
	GameID      uuid.UUID        `json:"game_id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Status      TournamentStatus `json:"status"`
	BracketType BracketType      `json:"bracket_type"`
	MaxPlayers  int              `json:"max_players"`
	EntryFee    int64            `json:"entry_fee"`    // In smallest currency unit (paise)
	PrizePool   int64            `json:"prize_pool"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       *time.Time       `json:"end_at,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// Domain methods — business logic lives on the entity
func (t *Tournament) CanAcceptRegistration() bool {
	return t.Status == TournamentStatusOpen
}

func (t *Tournament) Start() error {
	if t.Status != TournamentStatusOpen {
		return ErrTournamentNotOpen
	}
	t.Status = TournamentStatusInProgress
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Tournament) Complete() error {
	if t.Status != TournamentStatusInProgress {
		return ErrTournamentNotInProgress
	}
	t.Status = TournamentStatusCompleted
	now := time.Now()
	t.EndAt = &now
	t.UpdatedAt = now
	return nil
}
```

```go
// apps/api/internal/domain/entity/errors.go
package entity

import "errors"

var (
	ErrTournamentNotOpen       = errors.New("tournament is not open for registration")
	ErrTournamentNotInProgress = errors.New("tournament is not in progress")
	ErrTournamentFull          = errors.New("tournament has reached maximum players")
	ErrPlayerAlreadyRegistered = errors.New("player is already registered")
	ErrInvalidScore            = errors.New("invalid score submission")
	ErrTenantNotFound          = errors.New("tenant not found")
	ErrGameNotFound            = errors.New("game not found")
	ErrUnauthorized            = errors.New("unauthorized")
)
```

### 4.4 Port Interfaces — Repository Contracts

```go
// apps/api/internal/port/repository/tournament_repo.go
package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/google/uuid"
)

// TournamentRepository defines the contract for tournament data access.
// Implementations can be PostgreSQL, MySQL, SQLite, or any relational DB.
// The interface is DB-agnostic — no SQL, no driver types leak through.
type TournamentRepository interface {
	Create(ctx context.Context, tournament *entity.Tournament) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Tournament, error)
	List(ctx context.Context, tenantID uuid.UUID, filter TournamentFilter, page pagination.Params) (*pagination.Result[entity.Tournament], error)
	Update(ctx context.Context, tournament *entity.Tournament) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

type TournamentFilter struct {
	Status  *entity.TournamentStatus
	GameID  *uuid.UUID
	Search  *string
}
```

```go
// apps/api/internal/port/repository/unit_of_work.go
package repository

import "context"

// UnitOfWork provides transactional boundaries across repositories.
// The implementation handles DB-specific transaction mechanics.
type UnitOfWork interface {
	// Begin starts a transaction and returns a context carrying it.
	Begin(ctx context.Context) (context.Context, error)
	// Commit commits the transaction in the context.
	Commit(ctx context.Context) error
	// Rollback rolls back the transaction in the context.
	Rollback(ctx context.Context) error
}
```

### 4.5 Use Case Layer

```go
// apps/api/internal/usecase/tournament/create.go
package tournament

import (
	"context"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CreateInput struct {
	GameID      uuid.UUID
	Name        string
	Description string
	BracketType entity.BracketType
	MaxPlayers  int
	EntryFee    int64
	StartAt     time.Time
}

type CreateOutput struct {
	Tournament *entity.Tournament
}

type CreateUseCase struct {
	tournamentRepo repository.TournamentRepository
	gameRepo       repository.GameRepository
	eventBus       portservice.EventBus
}

func NewCreateUseCase(
	tournamentRepo repository.TournamentRepository,
	gameRepo repository.GameRepository,
	eventBus portservice.EventBus,
) *CreateUseCase {
	return &CreateUseCase{
		tournamentRepo: tournamentRepo,
		gameRepo:       gameRepo,
		eventBus:       eventBus,
	}
}

func (uc *CreateUseCase) Execute(ctx context.Context, input CreateInput) (*CreateOutput, error) {
	tenantID := tenant.FromContext(ctx)

	// Verify game exists for this tenant
	game, err := uc.gameRepo.GetByID(ctx, tenantID, input.GameID)
	if err != nil {
		return nil, err
	}
	if game == nil {
		return nil, entity.ErrGameNotFound
	}

	tournament := &entity.Tournament{
		ID:          uuid.New(),
		TenantID:    tenantID,
		GameID:      input.GameID,
		Name:        input.Name,
		Description: input.Description,
		Status:      entity.TournamentStatusDraft,
		BracketType: input.BracketType,
		MaxPlayers:  input.MaxPlayers,
		EntryFee:    input.EntryFee,
		StartAt:     input.StartAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := uc.tournamentRepo.Create(ctx, tournament); err != nil {
		return nil, err
	}

	// Publish domain event (async — does not block response)
	_ = uc.eventBus.Publish(ctx, "tournament.created", tournament)

	return &CreateOutput{Tournament: tournament}, nil
}
```

---

## 5. Frontend Architecture (React)

### 5.1 Clean Architecture Layers (Frontend)

```
┌─────────────────────────────────────────────────────┐
│           LAYER 4: FRAMEWORK (React, MUI)            │
│  App.tsx, Router, MUI ThemeProvider                   │
├─────────────────────────────────────────────────────┤
│         LAYER 3: PRESENTATION (Components)           │
│  TournamentCard, BracketView, LeaderboardTable       │
│  (Pure UI — receives data via props/hooks)           │
├─────────────────────────────────────────────────────┤
│          LAYER 2: APPLICATION (Hooks + State)        │
│  useTournaments, useBracket, useLeaderboard          │
│  (React Query + Zustand — orchestration)             │
├─────────────────────────────────────────────────────┤
│           LAYER 1: DOMAIN (Types + Services)         │
│  Tournament, Game, Player types                      │
│  API service functions (httpClient abstractions)     │
│  (Pure TypeScript — no React dependencies)           │
└─────────────────────────────────────────────────────┘
```

### 5.2 Theme System (MUI — Variable-Overridable)

```typescript
// apps/web/src/theme/index.ts
import { createTheme, ThemeOptions } from '@mui/material/styles';
import { palette, TenantPalette } from './palette';
import { typography } from './typography';
import { breakpoints } from './breakpoints';
import { getComponentOverrides } from './overrides';

// Default theme — can be overridden per tenant
const defaultThemeOptions: ThemeOptions = {
  palette,
  typography,
  breakpoints,
  shape: { borderRadius: 8 },
  spacing: 8,
};

export const createAppTheme = (tenantPalette?: Partial<TenantPalette>) => {
  const mergedPalette = tenantPalette
    ? { ...palette, ...tenantPalette }
    : palette;

  const theme = createTheme({
    ...defaultThemeOptions,
    palette: mergedPalette,
  });

  // Apply component overrides after theme is created (access theme tokens)
  theme.components = getComponentOverrides(theme);

  return theme;
};

export const defaultTheme = createAppTheme();
```

```typescript
// apps/web/src/theme/palette.ts
export interface TenantPalette {
  primary: { main: string; light?: string; dark?: string };
  secondary: { main: string; light?: string; dark?: string };
  background: { default: string; paper: string };
}

export const palette: TenantPalette & Record<string, any> = {
  mode: 'dark',
  primary: {
    main: '#6C5CE7',    // ArenaForge purple
    light: '#A29BFE',
    dark: '#4834D4',
  },
  secondary: {
    main: '#00CEC9',
    light: '#81ECEC',
    dark: '#009688',
  },
  background: {
    default: '#0A0A0F',
    paper: '#14141F',
  },
  error: { main: '#FF6B6B' },
  warning: { main: '#FECA57' },
  success: { main: '#00B894' },
};
```

```typescript
// apps/web/src/theme/breakpoints.ts
// Responsive-first — mobile as base, scale up
export const breakpoints = {
  values: {
    xs: 0,      // Mobile portrait
    sm: 600,    // Mobile landscape / small tablet
    md: 900,    // Tablet
    lg: 1200,   // Desktop
    xl: 1536,   // Large desktop
  },
};
```

```typescript
// apps/web/src/theme/overrides.ts
import { Theme, Components } from '@mui/material/styles';

export const getComponentOverrides = (theme: Theme): Components => ({
  MuiButton: {
    styleOverrides: {
      root: {
        textTransform: 'none',   // No uppercase buttons
        fontWeight: 600,
        borderRadius: theme.shape.borderRadius,
      },
    },
    defaultProps: {
      disableElevation: true,
    },
  },
  MuiCard: {
    styleOverrides: {
      root: {
        backgroundImage: 'none',  // Remove MUI card gradient
        border: `1px solid ${theme.palette.divider}`,
      },
    },
  },
  MuiTextField: {
    defaultProps: {
      variant: 'outlined',
      size: 'small',
    },
  },
  MuiContainer: {
    defaultProps: {
      maxWidth: 'lg',
    },
  },
});
```

### 5.3 HTTP Client Abstraction (Decoupled)

```typescript
// apps/web/src/shared/services/httpClient.ts
import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios';

export interface HttpClient {
  get<T>(url: string, config?: AxiosRequestConfig): Promise<T>;
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T>;
  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T>;
  delete<T>(url: string, config?: AxiosRequestConfig): Promise<T>;
}

const createHttpClient = (): HttpClient => {
  const instance: AxiosInstance = axios.create({
    baseURL: import.meta.env.VITE_API_URL,
    timeout: 15000,
    headers: { 'Content-Type': 'application/json' },
  });

  // Request interceptor — inject auth token + tenant ID
  instance.interceptors.request.use((config) => {
    const token = localStorage.getItem('auth_token');
    const tenantId = localStorage.getItem('tenant_id');

    if (token) config.headers.Authorization = `Bearer ${token}`;
    if (tenantId) config.headers['X-Tenant-ID'] = tenantId;

    return config;
  });

  // Response interceptor — unwrap data, handle errors
  instance.interceptors.response.use(
    (response: AxiosResponse) => response.data,
    (error) => {
      if (error.response?.status === 401) {
        // Redirect to login or refresh token
        window.dispatchEvent(new CustomEvent('auth:expired'));
      }
      return Promise.reject(error.response?.data || error);
    }
  );

  return {
    get: <T>(url: string, config?: AxiosRequestConfig) =>
      instance.get<T, T>(url, config),
    post: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
      instance.post<T, T>(url, data, config),
    put: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
      instance.put<T, T>(url, data, config),
    delete: <T>(url: string, config?: AxiosRequestConfig) =>
      instance.delete<T, T>(url, config),
  };
};

export const httpClient = createHttpClient();
```

### 5.4 Feature Module Example (Tournaments)

```typescript
// apps/web/src/features/tournaments/types/tournament.ts
export interface Tournament {
  id: string;
  tenantId: string;
  gameId: string;
  name: string;
  description: string;
  status: TournamentStatus;
  bracketType: BracketType;
  maxPlayers: number;
  entryFee: number;
  prizePool: number;
  startAt: string;
  endAt?: string;
  createdAt: string;
  updatedAt: string;
}

export type TournamentStatus = 'draft' | 'open' | 'in_progress' | 'completed' | 'cancelled';
export type BracketType = 'single_elimination' | 'double_elimination' | 'round_robin' | 'swiss';

export interface CreateTournamentInput {
  gameId: string;
  name: string;
  description: string;
  bracketType: BracketType;
  maxPlayers: number;
  entryFee: number;
  startAt: string;
}
```

```typescript
// apps/web/src/features/tournaments/services/tournamentApi.ts
import { httpClient } from '@/shared/services/httpClient';
import { Tournament, CreateTournamentInput } from '../types/tournament';
import { PaginatedResponse, PaginationParams } from '@/shared/types/api';

export const tournamentApi = {
  list: (params?: PaginationParams) =>
    httpClient.get<PaginatedResponse<Tournament>>('/tournaments', { params }),

  getById: (id: string) =>
    httpClient.get<Tournament>(`/tournaments/${id}`),

  create: (input: CreateTournamentInput) =>
    httpClient.post<Tournament>('/tournaments', input),

  update: (id: string, input: Partial<CreateTournamentInput>) =>
    httpClient.put<Tournament>(`/tournaments/${id}`, input),

  delete: (id: string) =>
    httpClient.delete<void>(`/tournaments/${id}`),
};
```

```typescript
// apps/web/src/features/tournaments/hooks/useTournaments.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { tournamentApi } from '../services/tournamentApi';
import { CreateTournamentInput } from '../types/tournament';

const QUERY_KEY = ['tournaments'];

export const useTournaments = (params?: Record<string, string>) => {
  return useQuery({
    queryKey: [...QUERY_KEY, params],
    queryFn: () => tournamentApi.list(params),
  });
};

export const useTournament = (id: string) => {
  return useQuery({
    queryKey: [...QUERY_KEY, id],
    queryFn: () => tournamentApi.getById(id),
    enabled: !!id,
  });
};

export const useCreateTournament = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateTournamentInput) => tournamentApi.create(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: QUERY_KEY });
    },
  });
};
```

```tsx
// apps/web/src/features/tournaments/components/TournamentCard.tsx
import { Card, CardContent, CardActions, Typography, Chip, Button, Box } from '@mui/material';
import { Tournament } from '../types/tournament';

interface TournamentCardProps {
  tournament: Tournament;
  onView: (id: string) => void;
  onJoin?: (id: string) => void;
}

const statusColorMap: Record<string, 'default' | 'primary' | 'success' | 'warning' | 'error'> = {
  draft: 'default',
  open: 'primary',
  in_progress: 'warning',
  completed: 'success',
  cancelled: 'error',
};

export const TournamentCard = ({ tournament, onView, onJoin }: TournamentCardProps) => {
  return (
    <Card sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <CardContent sx={{ flexGrow: 1 }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
          <Typography variant="h6" component="h3" noWrap>
            {tournament.name}
          </Typography>
          <Chip
            label={tournament.status.replace('_', ' ')}
            color={statusColorMap[tournament.status]}
            size="small"
          />
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          {tournament.description}
        </Typography>
        <Box sx={{ display: 'flex', gap: 2, flexWrap: 'wrap' }}>
          <Typography variant="caption">
            Max: {tournament.maxPlayers} players
          </Typography>
          {tournament.entryFee > 0 && (
            <Typography variant="caption">
              Entry: ₹{(tournament.entryFee / 100).toFixed(0)}
            </Typography>
          )}
          {tournament.prizePool > 0 && (
            <Typography variant="caption" color="success.main">
              Prize: ₹{(tournament.prizePool / 100).toFixed(0)}
            </Typography>
          )}
        </Box>
      </CardContent>
      <CardActions sx={{ px: 2, pb: 2 }}>
        <Button size="small" onClick={() => onView(tournament.id)}>
          View
        </Button>
        {tournament.status === 'open' && onJoin && (
          <Button size="small" variant="contained" onClick={() => onJoin(tournament.id)}>
            Join
          </Button>
        )}
      </CardActions>
    </Card>
  );
};
```

### 5.5 App Shell with Responsive Layout

```tsx
// apps/web/src/shared/components/layout/AppShell.tsx
import { useState } from 'react';
import {
  Box, Drawer, AppBar, Toolbar, IconButton, Typography,
  useMediaQuery, useTheme
} from '@mui/material';
import MenuIcon from '@mui/icons-material/Menu';
import { Outlet } from 'react-router-dom';
import { Sidebar } from './Sidebar';

const DRAWER_WIDTH = 260;

export const AppShell = () => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const [mobileOpen, setMobileOpen] = useState(false);

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      {/* Top Bar */}
      <AppBar
        position="fixed"
        sx={{
          width: { md: `calc(100% - ${DRAWER_WIDTH}px)` },
          ml: { md: `${DRAWER_WIDTH}px` },
        }}
      >
        <Toolbar>
          {isMobile && (
            <IconButton
              edge="start"
              color="inherit"
              onClick={() => setMobileOpen(!mobileOpen)}
              sx={{ mr: 2 }}
            >
              <MenuIcon />
            </IconButton>
          )}
          <Typography variant="h6" noWrap>
            ArenaForge
          </Typography>
        </Toolbar>
      </AppBar>

      {/* Sidebar — responsive drawer */}
      <Box component="nav" sx={{ width: { md: DRAWER_WIDTH }, flexShrink: 0 }}>
        <Drawer
          variant={isMobile ? 'temporary' : 'permanent'}
          open={isMobile ? mobileOpen : true}
          onClose={() => setMobileOpen(false)}
          sx={{
            '& .MuiDrawer-paper': {
              width: DRAWER_WIDTH,
              boxSizing: 'border-box',
            },
          }}
        >
          <Sidebar onNavigate={() => isMobile && setMobileOpen(false)} />
        </Drawer>
      </Box>

      {/* Main Content */}
      <Box
        component="main"
        sx={{
          flexGrow: 1,
          p: { xs: 2, sm: 3 },
          mt: 8,
          width: { md: `calc(100% - ${DRAWER_WIDTH}px)` },
        }}
      >
        <Outlet />
      </Box>
    </Box>
  );
};
```

---

## 6. Multi-Tenancy

### 6.1 Strategy Overview

```
┌──────────────────────────────────────────────────────┐
│                 TENANT RESOLUTION                     │
│  Request arrives → Middleware extracts tenant from:    │
│  1. X-Tenant-ID header (API clients)                 │
│  2. Subdomain (tenant1.arenaforge.com)               │
│  3. Path prefix (/t/{tenant}/...)                    │
│  → Tenant context injected into request context       │
└───────────────────────┬──────────────────────────────┘
                        │
         ┌──────────────┴──────────────┐
         │                             │
    ┌────▼─────┐                ┌──────▼──────┐
    │  SHARED  │                │  DEDICATED   │
    │   MODE   │                │    MODE      │
    ├──────────┤                ├─────────────┤
    │ Single DB│                │ Separate DB  │
    │ RLS/WHERE│                │ per tenant   │
    │ clause   │                │ own schema   │
    │ on every │                │ full isolate │
    │ query    │                │              │
    └──────────┘                └─────────────┘
```

### 6.2 Tenant Context (Go)

```go
// apps/api/pkg/tenant/context.go
package tenant

import (
	"context"

	"github.com/google/uuid"
)

type contextKey struct{}

// WithTenant adds tenant ID to context.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, contextKey{}, tenantID)
}

// FromContext extracts tenant ID from context. Panics if missing.
func FromContext(ctx context.Context) uuid.UUID {
	id, ok := ctx.Value(contextKey{}).(uuid.UUID)
	if !ok {
		panic("tenant ID not found in context — tenant middleware missing?")
	}
	return id
}

// FromContextSafe extracts tenant ID, returning false if missing.
func FromContextSafe(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(contextKey{}).(uuid.UUID)
	return id, ok
}
```

### 6.3 Tenant Middleware (Fiber)

```go
// apps/api/internal/adapter/http/middleware/tenant.go
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type TenantMiddleware struct {
	tenantRepo   repository.TenantRepository
	headerName   string
	defaultID    string
}

func NewTenantMiddleware(
	tenantRepo repository.TenantRepository,
	headerName string,
	defaultID string,
) *TenantMiddleware {
	return &TenantMiddleware{
		tenantRepo: tenantRepo,
		headerName: headerName,
		defaultID:  defaultID,
	}
}

func (m *TenantMiddleware) Handle() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Resolution order: header > subdomain > default
		tenantIDStr := c.Get(m.headerName)

		if tenantIDStr == "" {
			// Try subdomain: tenant1.arenaforge.com
			host := c.Hostname()
			parts := strings.Split(host, ".")
			if len(parts) >= 3 {
				tenantIDStr = parts[0]
			}
		}

		if tenantIDStr == "" {
			tenantIDStr = m.defaultID
		}

		tenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid tenant identifier",
			})
		}

		// Inject into Go context
		ctx := tenant.WithTenant(c.UserContext(), tenantID)
		c.SetUserContext(ctx)

		return c.Next()
	}
}
```

### 6.4 Tenant-Aware Repository (Shared Mode)

```go
// apps/api/internal/adapter/persistence/repository/tournament_repo_impl.go
package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type tournamentRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewTournamentRepository(db *sqlx.DB, d dialect.Dialect) *tournamentRepoImpl {
	return &tournamentRepoImpl{db: db, dialect: d}
}

func (r *tournamentRepoImpl) Create(ctx context.Context, t *entity.Tournament) error {
	query := r.dialect.InsertTournament()
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.TenantID, t.GameID, t.Name, t.Description,
		t.Status, t.BracketType, t.MaxPlayers, t.EntryFee,
		t.PrizePool, t.StartAt, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *tournamentRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Tournament, error) {
	// ALWAYS filter by tenant_id — this is the shared-mode isolation guarantee
	query := r.dialect.SelectTournamentByID()
	var t entity.Tournament
	err := r.db.GetContext(ctx, &t, query, tenantID, id)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tournamentRepoImpl) List(
	ctx context.Context,
	tenantID uuid.UUID,
	filter interface{},
	page pagination.Params,
) (*pagination.Result[entity.Tournament], error) {
	// Tenant ID is always the first WHERE clause — non-negotiable
	query := fmt.Sprintf(
		"SELECT * FROM tournaments WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
	)
	var tournaments []entity.Tournament
	err := r.db.SelectContext(ctx, &tournaments, query, tenantID, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	return &pagination.Result[entity.Tournament]{Items: tournaments}, nil
}
```

---

## 7. Database Agnostic Layer

### 7.1 Dialect Interface

```go
// apps/api/internal/adapter/persistence/dialect/dialect.go
package dialect

// Dialect abstracts database-specific SQL syntax.
// Each method returns a raw SQL string with positional placeholders.
// PostgreSQL uses $1,$2. MySQL uses ?. The dialect handles this.
type Dialect interface {
	// Name returns the dialect name (postgres, mysql, sqlite).
	Name() string

	// Placeholder returns the positional placeholder for the given index.
	// PostgreSQL: $1, $2. MySQL/SQLite: ?, ?.
	Placeholder(index int) string

	// --- Tournament queries ---
	InsertTournament() string
	SelectTournamentByID() string
	UpdateTournament() string
	DeleteTournament() string

	// --- Game queries ---
	InsertGame() string
	SelectGameByID() string

	// --- Migrations ---
	// SupportsRLS returns whether the dialect supports Row-Level Security.
	SupportsRLS() bool
	// UUIDType returns the column type for UUID.
	UUIDType() string
	// TimestampType returns the column type for timestamps.
	TimestampType() string
	// JSONType returns the column type for JSON data.
	JSONType() string
}
```

```go
// apps/api/internal/adapter/persistence/dialect/postgres.go
package dialect

import "fmt"

type PostgresDialect struct{}

func NewPostgres() *PostgresDialect { return &PostgresDialect{} }

func (d *PostgresDialect) Name() string                 { return "postgres" }
func (d *PostgresDialect) Placeholder(i int) string      { return fmt.Sprintf("$%d", i) }
func (d *PostgresDialect) SupportsRLS() bool             { return true }
func (d *PostgresDialect) UUIDType() string              { return "UUID" }
func (d *PostgresDialect) TimestampType() string         { return "TIMESTAMPTZ" }
func (d *PostgresDialect) JSONType() string              { return "JSONB" }

func (d *PostgresDialect) InsertTournament() string {
	return `INSERT INTO tournaments
		(id, tenant_id, game_id, name, description, status, bracket_type,
		 max_players, entry_fee, prize_pool, start_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`
}

func (d *PostgresDialect) SelectTournamentByID() string {
	return `SELECT * FROM tournaments WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) UpdateTournament() string {
	return `UPDATE tournaments SET name=$3, description=$4, status=$5,
		bracket_type=$6, max_players=$7, entry_fee=$8, prize_pool=$9,
		start_at=$10, updated_at=$11
		WHERE tenant_id=$1 AND id=$2`
}

func (d *PostgresDialect) DeleteTournament() string {
	return `DELETE FROM tournaments WHERE tenant_id = $1 AND id = $2`
}

func (d *PostgresDialect) InsertGame() string {
	return `INSERT INTO games
		(id, tenant_id, name, description, genre, platform_tags, build_url,
		 thumbnail_url, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
}

func (d *PostgresDialect) SelectGameByID() string {
	return `SELECT * FROM games WHERE tenant_id = $1 AND id = $2`
}
```

```go
// apps/api/internal/adapter/persistence/dialect/mysql.go
package dialect

type MySQLDialect struct{}

func NewMySQL() *MySQLDialect { return &MySQLDialect{} }

func (d *MySQLDialect) Name() string                 { return "mysql" }
func (d *MySQLDialect) Placeholder(i int) string      { return "?" }
func (d *MySQLDialect) SupportsRLS() bool             { return false }
func (d *MySQLDialect) UUIDType() string              { return "CHAR(36)" }
func (d *MySQLDialect) TimestampType() string         { return "DATETIME(6)" }
func (d *MySQLDialect) JSONType() string              { return "JSON" }

func (d *MySQLDialect) InsertTournament() string {
	return `INSERT INTO tournaments
		(id, tenant_id, game_id, name, description, status, bracket_type,
		 max_players, entry_fee, prize_pool, start_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`
}

func (d *MySQLDialect) SelectTournamentByID() string {
	return `SELECT * FROM tournaments WHERE tenant_id = ? AND id = ?`
}

// ... remaining methods follow same pattern with ? placeholders
func (d *MySQLDialect) UpdateTournament() string { return "" } // TODO
func (d *MySQLDialect) DeleteTournament() string { return "" } // TODO
func (d *MySQLDialect) InsertGame() string       { return "" } // TODO
func (d *MySQLDialect) SelectGameByID() string   { return "" } // TODO
```

### 7.2 Database Connection Factory

```go
// apps/api/internal/infra/database/connection.go
package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
)

// NewConnection creates a database connection based on the configured dialect.
// Swapping databases requires only changing DB_DIALECT in the config.
func NewConnection(cfg config.DatabaseConfig) (*sqlx.DB, dialect.Dialect, error) {
	var (
		dsn     string
		driver  string
		d       dialect.Dialect
	)

	switch cfg.Dialect {
	case "postgres":
		driver = "postgres"
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
		)
		d = dialect.NewPostgres()

	case "mysql":
		driver = "mysql"
		dsn = fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?parseTime=true",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name,
		)
		d = dialect.NewMySQL()

	case "sqlite":
		driver = "sqlite3"
		dsn = cfg.Name // File path
		d = dialect.NewSQLite()

	default:
		return nil, nil, fmt.Errorf("unsupported database dialect: %s", cfg.Dialect)
	}

	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to %s: %w", cfg.Dialect, err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	return db, d, nil
}
```

---

## 8. Dependency Injection

### 8.1 DI Container

```go
// apps/api/internal/infra/di/container.go
package di

import (
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/cache"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/event"
	httphandler "github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/handler"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/middleware"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	persistrepo "github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/repository"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/database"
	ucTournament "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tournament"
)

// Container holds all wired dependencies.
// This is the ONLY place where concrete implementations are chosen.
// Swapping a database, cache, or payment provider means changing ONE line here.
type Container struct {
	// Infrastructure
	DB      *sqlx.DB
	Redis   *redis.Client
	Dialect dialect.Dialect

	// Middleware
	TenantMiddleware *middleware.TenantMiddleware
	AuthMiddleware   *middleware.AuthMiddleware

	// Handlers (driving adapters)
	TournamentHandler  *httphandler.TournamentHandler
	GameHandler        *httphandler.GameHandler
	LeaderboardHandler *httphandler.LeaderboardHandler
	JamHandler         *httphandler.JamHandler
	AuthHandler        *httphandler.AuthHandler
	HealthHandler      *httphandler.HealthHandler

	// Migrator
	Migrator database.Migrator
}

func NewContainer(cfg *config.Config) (*Container, error) {
	c := &Container{}

	// --- Layer 4: Infrastructure ---

	// Database (dialect-aware)
	db, d, err := database.NewConnection(cfg.Database)
	if err != nil {
		return nil, err
	}
	c.DB = db
	c.Dialect = d

	// Redis
	c.Redis = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// --- Layer 3: Adapters (driven) ---

	// Repositories — swappable by changing the dialect
	tenantRepo := persistrepo.NewTenantRepository(db, d)
	gameRepo := persistrepo.NewGameRepository(db, d)
	tournamentRepo := persistrepo.NewTournamentRepository(db, d)
	// matchRepo := persistrepo.NewMatchRepository(db, d)
	// leaderboardRepo := persistrepo.NewLeaderboardRepository(db, d)
	// jamRepo := persistrepo.NewJamRepository(db, d)

	// Cache
	_ = cache.NewRedisCache(c.Redis)

	// Event bus — swap memory_bus for redis_bus or nats_bus
	eventBus := event.NewMemoryBus()

	// --- Layer 2: Use Cases ---

	createTournamentUC := ucTournament.NewCreateUseCase(tournamentRepo, gameRepo, eventBus)
	// joinTournamentUC := ucTournament.NewJoinUseCase(...)
	// submitScoreUC := ucTournament.NewSubmitScoreUseCase(...)

	// --- Layer 3: Adapters (driving) ---

	c.TournamentHandler = httphandler.NewTournamentHandler(createTournamentUC)
	// c.GameHandler = httphandler.NewGameHandler(...)
	// c.LeaderboardHandler = httphandler.NewLeaderboardHandler(...)
	c.HealthHandler = httphandler.NewHealthHandler(db, c.Redis)

	// Middleware
	c.TenantMiddleware = middleware.NewTenantMiddleware(
		tenantRepo, cfg.Tenant.Header, cfg.Tenant.DefaultID,
	)

	return c, nil
}

func (c *Container) Close() {
	if c.DB != nil {
		_ = c.DB.Close()
	}
	if c.Redis != nil {
		_ = c.Redis.Close()
	}
}
```

### 8.2 Principle: Swap Without Dependency

```
To swap PostgreSQL for MySQL:
  1. Change DB_DIALECT=mysql in .env
  2. That's it. The Dialect interface handles SQL differences.
  3. No use case or domain code changes.

To swap Razorpay for Stripe:
  1. Create adapter/payment/stripe.go implementing port/service/PaymentService
  2. Change ONE line in di/container.go: paymentSvc = payment.NewStripe(...)
  3. No use case changes. The port interface is the contract.

To swap Redis for Memcached:
  1. Create adapter/cache/memcached.go implementing port/service/CacheService
  2. Change ONE line in di/container.go
  3. No use case changes.

This is the Dependency Inversion Principle in practice.
The inner layers define interfaces (ports).
The outer layers provide implementations (adapters).
The DI container wires them together.
```

---

## 9. Cloud-Native Configuration

### 9.1 Config Structure

```go
// apps/api/internal/infra/config/config.go
package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Storage  StorageConfig
	Auth     AuthConfig
	Tenant   TenantConfig
}

type AppConfig struct {
	Env      string `mapstructure:"env"`
	Port     string `mapstructure:"port"`
	LogLevel string `mapstructure:"log_level"`
}

type DatabaseConfig struct {
	Dialect      string `mapstructure:"dialect"`
	Host         string `mapstructure:"host"`
	Port         string `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Name         string `mapstructure:"name"`
	SSLMode      string `mapstructure:"ssl_mode"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type StorageConfig struct {
	Provider  string `mapstructure:"provider"`
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

type AuthConfig struct {
	Provider string `mapstructure:"provider"`
	Secret   string `mapstructure:"secret"`
	Expiry   string `mapstructure:"expiry"`
}

type TenantConfig struct {
	Mode      string `mapstructure:"mode"`       // shared | dedicated
	Header    string `mapstructure:"header"`
	DefaultID string `mapstructure:"default_id"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./internal/infra/config")
	viper.AddConfigPath(".")

	// Environment variable overrides (12-factor app)
	viper.SetEnvPrefix("AF")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("app.env", "development")
	viper.SetDefault("app.port", "8080")
	viper.SetDefault("app.log_level", "debug")
	viper.SetDefault("database.dialect", "postgres")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("tenant.mode", "shared")
	viper.SetDefault("tenant.header", "X-Tenant-ID")

	// Try reading config file (optional — env vars take precedence)
	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

### 9.2 Dockerfile (Multi-Stage)

```dockerfile
# deploy/docker/Dockerfile.api
# Stage 1: Build
FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git gcc musl-dev
WORKDIR /app
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /arenaforge-api ./cmd/server/main.go

# Stage 2: Runtime
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /arenaforge-api /usr/local/bin/arenaforge-api
EXPOSE 8080
ENTRYPOINT ["arenaforge-api"]
```

```dockerfile
# deploy/docker/Dockerfile.web
# Stage 1: Build
FROM node:20-alpine AS builder
RUN corepack enable
WORKDIR /app
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/web/package.json apps/web/
RUN pnpm install --frozen-lockfile
COPY apps/web/ apps/web/
RUN pnpm --filter @arenaforge/web build

# Stage 2: Serve
FROM nginx:alpine
COPY deploy/docker/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/apps/web/dist /usr/share/nginx/html
EXPOSE 80
```

### 9.3 Health Check Endpoint

```go
// apps/api/internal/adapter/http/handler/health_handler.go
package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db    *sqlx.DB
	redis *redis.Client
}

func NewHealthHandler(db *sqlx.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

// Liveness — is the process alive?
func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// Readiness — can we serve traffic?
func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 3*time.Second)
	defer cancel()

	checks := fiber.Map{}

	// Database check
	if err := h.db.PingContext(ctx); err != nil {
		checks["database"] = "unhealthy"
		return c.Status(503).JSON(fiber.Map{"status": "not_ready", "checks": checks})
	}
	checks["database"] = "healthy"

	// Redis check
	if err := h.redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = "unhealthy"
		return c.Status(503).JSON(fiber.Map{"status": "not_ready", "checks": checks})
	}
	checks["redis"] = "healthy"

	return c.JSON(fiber.Map{"status": "ready", "checks": checks})
}
```

---

## 10. Development Workflow

### 10.1 Quick Start

```bash
# 1. Clone and setup
git clone <repo> && cd arenaforge
cp .env.example .env
make setup

# 2. Start development (runs infra + API + web in parallel)
make dev

# API:  http://localhost:8080
# Web:  http://localhost:5173
# DB:   localhost:5432
# Redis: localhost:6379
# MinIO: localhost:9001 (console)
```

### 10.2 API Conventions

```
Base URL: /api/v1

Routes:
  POST   /api/v1/auth/register
  POST   /api/v1/auth/login
  GET    /api/v1/tournaments
  POST   /api/v1/tournaments
  GET    /api/v1/tournaments/:id
  PUT    /api/v1/tournaments/:id
  DELETE /api/v1/tournaments/:id
  POST   /api/v1/tournaments/:id/join
  POST   /api/v1/tournaments/:id/matches/:matchId/score
  GET    /api/v1/games
  POST   /api/v1/games
  POST   /api/v1/games/:id/builds         (upload WebGL build)
  GET    /api/v1/leaderboards/:gameId
  POST   /api/v1/jams
  POST   /api/v1/jams/:id/submit
  POST   /api/v1/jams/:id/vote
  POST   /api/v1/jams/:id/convert         (jam -> tournament)
  GET    /api/v1/tenants/me
  PUT    /api/v1/tenants/me/branding

WebSocket:
  /ws?token=<jwt>&tenant=<id>
  Events: bracket.update, score.submitted, match.started, tournament.status

Health:
  GET  /healthz          (liveness)
  GET  /readyz           (readiness)
```

### 10.3 Git Conventions

```
Branch naming:
  feature/<feature-name>
  fix/<bug-description>
  chore/<task-description>

Commit format (Conventional Commits):
  feat(tournaments): add bracket generation for single elimination
  fix(auth): handle expired JWT refresh correctly
  chore(deps): update Fiber to v2.52
  docs(api): add OpenAPI spec for tournament endpoints

PR size: Keep PRs under 400 lines changed. Split large features into vertical slices.
```

### 10.4 VS Code Recommended Extensions

```json
// .vscode/extensions.json
{
  "recommendations": [
    "golang.go",
    "ms-vscode.vscode-typescript-next",
    "dbaeumer.vscode-eslint",
    "esbenp.prettier-vscode",
    "bradlc.vscode-tailwindcss",
    "humao.rest-client",
    "ms-azuretools.vscode-docker",
    "eamodio.gitlens",
    "formulahendry.auto-rename-tag",
    "mikestead.dotenv"
  ]
}
```

```json
// .vscode/settings.json
{
  "editor.defaultFormatter": "esbenp.prettier-vscode",
  "editor.formatOnSave": true,
  "[go]": {
    "editor.defaultFormatter": "golang.go",
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  },
  "go.lintTool": "golangci-lint",
  "go.lintFlags": ["--fast"],
  "typescript.preferences.importModuleSpecifier": "non-relative",
  "files.associations": {
    "*.css": "css"
  }
}
```

---

## 11. Architecture Decision Records

### ADR-001: Monorepo

**Status:** Accepted

**Context:** ArenaForge has a Go backend and React frontend that share types, build tooling, and deployment. At this stage the team is 2-3 developers.

**Decision:** Use a monorepo with pnpm workspaces for JS and Go modules in `apps/api`. Split to dedicated repos only when independent deploy cadence is required.

**Consequences:** Simplified dependency management, atomic commits across frontend and backend, single CI pipeline. Trade-off: larger clone size over time.

### ADR-002: Clean Architecture

**Status:** Accepted

**Decision:** Backend follows Hexagonal/Clean Architecture with four layers: Domain, Use Cases, Adapters, Infrastructure. Frontend follows feature-based Clean Architecture with types, services, hooks, and components per feature.

**Consequences:** Use cases are testable without HTTP or database. Adapters are swappable. Initial boilerplate is higher but pays off at scale.

### ADR-003: Database Agnosticism

**Status:** Accepted

**Decision:** Use a Dialect interface to abstract SQL differences. Use `jmoiron/sqlx` for DB-agnostic query execution. No ORM — raw SQL with type-safe mapping. PostgreSQL is the default, MySQL and SQLite are supported via dialect implementations.

**Consequences:** New databases require implementing the Dialect interface (~50 methods). Queries must avoid DB-specific syntax unless wrapped in dialect methods. PostgreSQL-specific features (RLS, JSONB operators) are available only when `SupportsRLS()` returns true.

### ADR-004: Multi-Tenancy

**Status:** Accepted

**Decision:** Support both shared (single DB, row-level tenant isolation) and dedicated (separate DB per tenant) modes. Shared mode uses `tenant_id` column on every table. Dedicated mode uses the DI container to resolve a per-tenant DB connection.

**Consequences:** Every query MUST include tenant_id. The repository layer enforces this — use cases never construct SQL directly. CI tests validate that no query path bypasses tenant filtering.

### ADR-005: Dependency Injection

**Status:** Accepted

**Decision:** Manual DI via a Container struct in `infra/di/container.go`. No DI framework (Wire, Dig, fx). The container is the single composition root.

**Consequences:** All wiring is explicit and readable. Adding a new dependency requires updating container.go. No magic, no reflection, no code generation. Trade-off: more manual wiring code, but Go's compile-time checks catch missing dependencies immediately.

---

## Quick Reference Card

```
make setup          # First-time setup (infra + deps + migrations)
make dev            # Start everything (API + Web + infra)
make dev-api        # Start Go backend only
make dev-web        # Start React frontend only
make test           # Run all tests
make lint           # Run all linters
make build          # Production build (API binary + Web static)
make clean          # Tear down everything

Environment:
  .env              # Local overrides (gitignored)
  .env.example      # Template (committed)
  AF_APP_PORT=8080  # Override via env var with AF_ prefix

Architecture:
  Domain  → Entity, Value Object, Domain Event
  UseCase → Application logic, orchestrates domain
  Port    → Interface contracts (repository, service)
  Adapter → Implementations (HTTP, DB, Redis, S3)
  Infra   → Wiring, config, server bootstrap
```