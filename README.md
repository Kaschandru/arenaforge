# ArenaForge

**The competitive layer for browser games.**

ArenaForge provides white-label tournament infrastructure for browser-game studios — tournaments, leaderboards, game jams, matchmaking, and a score-reporting SDK — all delivered as a multi-tenant SaaS platform.

---

## Quick Start

```bash
# 1. Clone and enter the repo
git clone <repo> && cd arenaforge

# 2. Start development — SQLite, no Docker required
./dev.sh                    # API (port 8080) + Web (port 5173)

# With PostgreSQL + Redis + MinIO via Docker
./dev.sh start --env uat
```

| Service | URL |
|---------|-----|
| Web frontend | http://localhost:5173 |
| API | http://localhost:8080 |
| API health | http://localhost:8080/healthz |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |
| MinIO console | http://localhost:9001 |

---

## Monorepo Structure

```
arenaforge/
├── apps/
│   ├── api/          # Go backend (Clean Architecture, Fiber)
│   └── web/          # React frontend (Vite, MUI, React Query)
├── packages/
│   └── sdk/          # @arenaforge/sdk — Score Reporting SDK
├── deploy/
│   ├── docker/       # Dockerfiles + docker-compose
│   └── k8s/          # Kubernetes manifests (planned)
├── docs/
│   ├── adr/          # Architecture Decision Records
│   └── api/          # OpenAPI spec
└── scripts/          # Developer tooling
```

---

## Architecture Overview

### Backend (Go)

Clean / Hexagonal Architecture with four layers:

```
Domain  →  Use Cases  →  Adapters  →  Infrastructure
```

- **Domain** (`internal/domain/`): Entities, value objects, domain events. Pure Go, zero external deps.
- **Use Cases** (`internal/usecase/`): Application logic, orchestrates the domain.
- **Ports** (`internal/port/`): Interface contracts for repositories and services.
- **Adapters** (`internal/adapter/`): HTTP handlers, persistence (postgres/mysql/sqlite), Redis cache, event bus.
- **Infra** (`internal/infra/`): Config loading, DI container, server bootstrap.

**Dependency Rule:** All dependencies point inward. Domain knows nothing about adapters or infra.

### Middleware Stack (Go / Fiber)

Request handling order on every inbound request:

```
Recover → RequestLogger → CORS → Compress → RateLimiter → TenantMW → AuthMW → Handler
```

| Middleware | Purpose |
|------------|---------|
| `Recover` | Catches panics, routes them through `GlobalErrorHandler` |
| `RequestLogger` | Assigns `X-Request-ID`, emits structured zerolog log on completion |
| `CORS` | Sets `Access-Control-*` headers |
| `Compress` | gzip response bodies |
| `RateLimiter` | 10 req/min on `/auth/*` to slow brute-force |
| `TenantMiddleware` | Resolves tenant from `X-Tenant-ID` header or subdomain |
| `AuthMiddleware` | Validates Bearer token (JWT or OIDC), stores `Claims` in Fiber locals |

**Global Error Handler** — All errors flow through `pkg/apierror.GlobalErrorHandler`. Handlers never write error JSON directly — they return an `*apierror.APIError` value:

```go
// In a handler
return apierror.NotFound("tournament")          // → 404
return apierror.Unauthorized("token expired")   // → 401
return apierror.UnprocessableEntity(err.Error()) // → 422
```

**Goroutine Worker Pool** — CPU-intensive work (bracket generation, leaderboard recalculation, score aggregation) runs through `pkg/worker.Pool`:

```go
// In a use case — never block the request goroutine
err := container.WorkerPool.Submit(ctx, func() error {
    return generateBracket(tournament)
})
```

### Frontend (React)

Feature-based Clean Architecture:

```
Types + Services  →  Hooks (React Query)  →  Components (MUI)
```

Each feature (`tournaments/`, `games/`, `leaderboard/`) is self-contained with its own types, API service, hooks, and components.

**Error handling** — two layers:
- `ErrorBoundary` wraps feature subtrees to catch render crashes
- `GlobalErrorToast` (mounted once in `main.tsx`) listens for `api:error` custom events dispatched by the httpClient interceptor

### Authentication

ArenaForge supports two auth backends — switch by changing one env var. No code changes required.

| Mode | Config | Flow |
|------|--------|------|
| **Forms (default)** | `AF_AUTH_PROVIDER=jwt` | POST `/auth/login` → HMAC-SHA256 JWT |
| **SSO / OIDC** | `AF_AUTH_PROVIDER=oidc` | GET `/auth/sso/redirect` → IdP → `/auth/sso/callback` → JWT |

OIDC supports any OpenID Connect provider: Okta, Azure AD, Google Workspace, Keycloak, Auth0.

```bash
# .env.uat — switch to SSO
AF_AUTH_PROVIDER=oidc
AF_OIDC_ISSUER_URL=https://your-idp.example.com
AF_OIDC_CLIENT_ID=arenaforge-api
```

Frontend (`VITE_AUTH_PROVIDER`) controls which UI to show — forms login or SSO button.

### Multi-Tenancy

Tenant resolution order: `X-Tenant-ID` header → subdomain → default.

All database queries are scoped by `tenant_id`. No cross-tenant data access is possible through the repository layer.

---

## Development Commands

```bash
# Recommended — dev.sh (environment-aware, zero Docker for local dev)
./dev.sh                       # SQLite dev: API + Web
./dev.sh start --env uat       # PostgreSQL UAT via Docker
./dev.sh stop / restart / status
./dev.sh migrate / migrate:down / seed / reset
./dev.sh logs api              # tail structured API logs
./dev.sh infra                 # start Redis + MinIO + Postgres

# Alternative — Make targets
make setup                     # first-time setup (Docker required)
make test && make lint && make build
```

---

## Environment Variables

All env vars use the `AF_` prefix. See `.env.example` for the full list.

Key variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `AF_DATABASE_DIALECT` | `sqlite` (dev) / `postgres` (uat) | Database engine |
| `AF_APP_PORT` | `8080` | API server port |
| `AF_APP_LOG_LEVEL` | `debug` (dev) / `warn` (prod) | zerolog level |
| `AF_AUTH_PROVIDER` | `jwt` | `jwt` (forms login) or `oidc` (SSO) |
| `AF_AUTH_SECRET` | — | JWT HMAC secret (required; ignored for OIDC) |
| `AF_OIDC_ISSUER_URL` | — | OIDC IdP base URL (e.g. `https://accounts.google.com`) |
| `AF_OIDC_CLIENT_ID` | — | Client ID registered with the IdP |
| `AF_TENANT_MODE` | `shared` | Tenancy mode (`shared` or `dedicated`) |

---

## API Conventions

```
Base URL: /api/v1

Endpoints:
  POST   /api/v1/auth/register
  POST   /api/v1/auth/login
  GET    /api/v1/tournaments
  POST   /api/v1/tournaments
  GET    /api/v1/tournaments/:id
  POST   /api/v1/tournaments/:id/join
  GET    /api/v1/games
  POST   /api/v1/games
  GET    /api/v1/leaderboards/:gameId
  POST   /api/v1/jams
  POST   /api/v1/jams/:id/submit

WebSocket: /ws?token=<jwt>&tenant=<id>
Health:    GET /healthz  GET /readyz
```

---

## Swapping Adapters (Dependency Inversion in Practice)

Change database dialect:
```
DB_DIALECT=mysql   # zero code changes required
```

Swap payment provider (Razorpay → Stripe):
1. Create `apps/api/internal/adapter/payment/stripe.go` implementing `port/service.PaymentService`
2. Change one line in `infra/di/container.go`

Swap event bus (in-memory → Redis Pub/Sub):
1. `adapter/event/redis_bus.go` already planned
2. Change one line in `infra/di/container.go`

---

## Architecture Decision Records

| ADR | Decision |
|-----|----------|
| [ADR-001](docs/adr/001-monorepo.md) | pnpm monorepo |
| [ADR-002](docs/adr/002-clean-architecture.md) | Clean / Hexagonal Architecture |
| [ADR-003](docs/adr/003-db-agnostic.md) | DB-agnostic Dialect interface |
| [ADR-004](docs/adr/004-multi-tenancy.md) | Row-level multi-tenancy |
| [ADR-005](docs/adr/005-di-pattern.md) | Manual DI container |

---

## Git Conventions

Branch names: `feature/<name>`, `fix/<description>`, `chore/<task>`

Commit format (Conventional Commits):
```
feat(tournaments): add bracket generation for single elimination
fix(auth): handle expired JWT refresh correctly
chore(deps): update Fiber to v2.52
```

PRs: Keep under 400 lines changed. Split large features into vertical slices.
