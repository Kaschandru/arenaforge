# ArenaForge — Claude Code Guide

This file gives Claude Code the context it needs to assist effectively on this codebase.

---

## Project Overview

ArenaForge is a **multi-tenant tournament platform for browser games**. It is a monorepo with:
- **Go backend** (`apps/api/`) — Clean Architecture, Fiber HTTP framework, PostgreSQL/MySQL/SQLite via Dialect abstraction
- **React frontend** (`apps/web/`) — Vite, MUI v5, React Query v5, Zustand, feature-based architecture
- **Score Reporting SDK** (`packages/sdk/`) — TypeScript, published as `@arenaforge/sdk`

---

## Critical Architecture Rules

### Backend (Go)

1. **Dependency direction is inward only.**
   - `domain/` → knows nothing outside itself
   - `usecase/` → imports `domain/` and `port/` only
   - `adapter/` → imports `usecase/`, `port/`, `domain/`
   - `infra/` → wires everything; the ONLY place concrete implementations are chosen

2. **Every repository query MUST include `tenant_id` as a WHERE condition.** This is the multi-tenancy isolation guarantee. Never write a query that fetches across tenants.

3. **SQL belongs in the Dialect layer.** `usecase/` and `domain/` code never constructs SQL strings. Repository implementations (`adapter/persistence/repository/`) hold all SQL via `dialect.*` methods.

4. **The DI container (`infra/di/container.go`) is the single composition root.** Swapping an adapter (DB, cache, payment) means changing ONE line there.

5. **No ORM.** We use `sqlx` for type-safe struct scanning. Raw SQL only.

6. **Module path:** `github.com/arenaforge/arenaforge/apps/api`

7. **Handlers never write error JSON.** Always return an `*apierror.APIError` and let `GlobalErrorHandler` serialise it:
   ```go
   return apierror.NotFound("tournament")        // 404
   return apierror.Unauthorized("token expired") // 401
   return apierror.BadRequest(err.Error())       // 400
   ```

8. **CPU-intensive work goes through the worker pool.** Never run bracket generation, leaderboard recalc, or score aggregation inline in a request goroutine:
   ```go
   err := container.WorkerPool.Submit(ctx, func() error {
       return generateBracket(tournament)
   })
   ```

9. **Structured logging via zerolog.** Use `log.Info()`, `log.Error()`, etc. — never `fmt.Println` or `log.Printf` in feature code. The logger is initialised in `main.go` from config (pretty in dev, JSON in prod).

10. **Auth is provider-agnostic.** Both `JWTAuthService` and `OIDCAuthService` implement `portservice.AuthService`. Switching providers is one env-var change (`AF_AUTH_PROVIDER`). No handler or use case code changes.

### Frontend (React / TypeScript)

1. **Feature-first structure.** Each feature (`features/tournaments/`, `features/games/`) owns its own `types/`, `services/`, `hooks/`, and `components/`. Do not reach across features.

2. **Data fetching lives in hooks, not components.** Components receive data via props or call hooks. They never call `httpClient` directly.

3. **`httpClient` is the only HTTP abstraction.** Do not import `axios` directly in feature files.

4. **`@/` is an alias for `src/`.** Use `@/shared/...` not relative paths for cross-feature imports.

5. **MUI v5** is the UI kit. Do not add Tailwind or other CSS frameworks.

6. **Error handling — two layers:**
   - Wrap page/feature subtrees in `<ErrorBoundary>` to catch render crashes
   - Never show raw `error` objects in UI — use `apierror.APIError` shape (`message`, `detail`, `request_id`)
   - The `GlobalErrorToast` (mounted in `main.tsx`) auto-shows 5xx API errors

7. **Auth via `useAuth()` hook.** Never read `localStorage` for the token in components — call `useAuth()` which reads from `AuthContext`.

8. **SSO + forms auth are configured via env, not code.** `VITE_AUTH_PROVIDER=oidc` switches the login UI; the backend handles token validation for both.

---

## Key File Locations

### Go Backend

| Purpose | File |
|---------|------|
| Entry point | [apps/api/cmd/server/main.go](apps/api/cmd/server/main.go) |
| DI container (wiring) | [apps/api/internal/infra/di/container.go](apps/api/internal/infra/di/container.go) |
| Config loading | [apps/api/internal/infra/config/config.go](apps/api/internal/infra/config/config.go) |
| HTTP router + middleware stack | [apps/api/internal/adapter/http/router.go](apps/api/internal/adapter/http/router.go) |
| Global error handler | [apps/api/pkg/apierror/errors.go](apps/api/pkg/apierror/errors.go) |
| Structured logger init | [apps/api/internal/infra/logger/logger.go](apps/api/internal/infra/logger/logger.go) |
| Request logger middleware | [apps/api/internal/adapter/http/middleware/request_logger.go](apps/api/internal/adapter/http/middleware/request_logger.go) |
| Auth middleware (JWT + OIDC) | [apps/api/internal/adapter/http/middleware/auth.go](apps/api/internal/adapter/http/middleware/auth.go) |
| JWT auth adapter | [apps/api/internal/adapter/auth/jwt_auth.go](apps/api/internal/adapter/auth/jwt_auth.go) |
| OIDC auth adapter | [apps/api/internal/adapter/auth/oidc_auth.go](apps/api/internal/adapter/auth/oidc_auth.go) |
| Auth service port | [apps/api/internal/port/service/auth_service.go](apps/api/internal/port/service/auth_service.go) |
| Worker pool (goroutines) | [apps/api/pkg/worker/pool.go](apps/api/pkg/worker/pool.go) |
| Tenant context | [apps/api/pkg/tenant/context.go](apps/api/pkg/tenant/context.go) |
| Domain errors | [apps/api/internal/domain/entity/errors.go](apps/api/internal/domain/entity/errors.go) |
| Dialect interface | [apps/api/internal/adapter/persistence/dialect/dialect.go](apps/api/internal/adapter/persistence/dialect/dialect.go) |
| DB connection factory | [apps/api/internal/infra/database/connection.go](apps/api/internal/infra/database/connection.go) |
| Tournament entity | [apps/api/internal/domain/entity/tournament.go](apps/api/internal/domain/entity/tournament.go) |
| Create tournament UC | [apps/api/internal/usecase/tournament/create.go](apps/api/internal/usecase/tournament/create.go) |
| Migration SQL files | [apps/api/internal/adapter/persistence/migration/migrations/](apps/api/internal/adapter/persistence/migration/migrations/) |

### Frontend

| Purpose | File |
|---------|------|
| App entry + provider wiring | [apps/web/src/main.tsx](apps/web/src/main.tsx) |
| Router | [apps/web/src/app/Router.tsx](apps/web/src/app/Router.tsx) |
| MUI theme | [apps/web/src/theme/index.ts](apps/web/src/theme/index.ts) |
| HTTP client (interceptors, refresh) | [apps/web/src/shared/services/httpClient.ts](apps/web/src/shared/services/httpClient.ts) |
| Auth context (JWT + SSO) | [apps/web/src/features/auth/context/AuthContext.tsx](apps/web/src/features/auth/context/AuthContext.tsx) |
| useAuth hook | [apps/web/src/features/auth/hooks/useAuth.ts](apps/web/src/features/auth/hooks/useAuth.ts) |
| Login form (forms + SSO button) | [apps/web/src/features/auth/components/LoginForm.tsx](apps/web/src/features/auth/components/LoginForm.tsx) |
| Error boundary | [apps/web/src/shared/components/ui/ErrorBoundary.tsx](apps/web/src/shared/components/ui/ErrorBoundary.tsx) |
| Global error toast | [apps/web/src/shared/components/ui/GlobalErrorToast.tsx](apps/web/src/shared/components/ui/GlobalErrorToast.tsx) |
| Tournament types | [apps/web/src/features/tournaments/types/tournament.ts](apps/web/src/features/tournaments/types/tournament.ts) |
| Tournament API service | [apps/web/src/features/tournaments/services/tournamentApi.ts](apps/web/src/features/tournaments/services/tournamentApi.ts) |
| Tournament hooks | [apps/web/src/features/tournaments/hooks/useTournaments.ts](apps/web/src/features/tournaments/hooks/useTournaments.ts) |
| App shell layout | [apps/web/src/shared/components/layout/AppShell.tsx](apps/web/src/shared/components/layout/AppShell.tsx) |

---

## Adding a New Feature (Checklist)

### Backend: New Domain Entity + Use Case

1. **Domain entity** → `internal/domain/entity/<entity>.go`
2. **Repository port** → `internal/port/repository/<entity>_repo.go`
3. **Service port** (if external service needed) → `internal/port/service/<service>.go`
4. **Use case** → `internal/usecase/<domain>/<action>.go`
5. **Repository implementation** → `internal/adapter/persistence/repository/<entity>_repo_impl.go`
6. **Dialect methods** → add to `dialect.go` interface + `postgres.go`, `mysql.go`, `sqlite.go`
7. **Migration SQL** → `internal/adapter/persistence/migration/migrations/<N>_create_<table>.sql`
8. **HTTP handler** → `internal/adapter/http/handler/<entity>_handler.go`
9. **Register route** → `internal/adapter/http/router.go`
10. **Wire in DI** → `internal/infra/di/container.go`

### Frontend: New Feature Module

1. `features/<name>/types/<entity>.ts` — TypeScript types
2. `features/<name>/services/<entity>Api.ts` — API calls via `httpClient`
3. `features/<name>/hooks/use<Entity>.ts` — React Query hooks
4. `features/<name>/components/<Entity>*.tsx` — React components
5. `features/<name>/index.ts` — barrel export
6. Register route in `app/Router.tsx`

---

## Running the Project

### Recommended: dev.sh (environment-aware)

```bash
./dev.sh                     # Start API (SQLite) + Web — no Docker needed
./dev.sh start --env uat     # Start with PostgreSQL via Docker
./dev.sh api                 # API only
./dev.sh web                 # Web only
./dev.sh stop                # Stop API + Web
./dev.sh restart             # Stop + re-migrate + start
./dev.sh migrate             # Apply pending migrations
./dev.sh migrate:down        # Roll back last migration
./dev.sh seed                # Insert dev seed data
./dev.sh reset               # Wipe SQLite DB + re-migrate + re-seed
./dev.sh infra               # Start Docker (Postgres, Redis, MinIO)
./dev.sh logs api            # Tail API logs
./dev.sh status              # Show running processes
```

### Alternative: Make targets

```bash
make setup          # First-time setup (requires Docker)
make dev            # Start API + Web + Docker infra
make test           # All tests
make lint           # All linters
make build          # Production build
make clean          # Tear down Docker volumes + build artifacts
```

---

## Environments

| Environment | Database | Command | Env file |
|-------------|----------|---------|----------|
| **dev** | SQLite (`apps/api/dev.db`) | `./dev.sh` | `.env.dev` |
| **uat** | PostgreSQL via Docker | `./dev.sh start --env uat` | `.env.uat` |
| **prod** | PostgreSQL/MySQL external | CI/CD injects secrets | `.env.prod` (gitignored) |

- All env vars use `AF_` prefix: e.g. `AF_DATABASE_DIALECT=sqlite`
- Config YAML at `apps/api/internal/infra/config/config.yaml` (env vars override YAML)
- The API **auto-migrates on startup** — no manual `migrate-up` step needed in normal dev

### Migration files

Migrations are **dialect-specific** and embedded in the binary at compile time via `//go:embed`:
```
apps/api/internal/adapter/persistence/migration/migrations/
  postgres/   ← PostgreSQL (UUID, TIMESTAMPTZ, JSONB)
  sqlite/     ← SQLite (TEXT UUIDs, DATETIME, TEXT JSON)
```
When adding a new migration, **create it in both directories**.

### Hot reload (Go)

Install `air` for Go hot reload (dev.sh uses it automatically if present):
```bash
go install github.com/air-verse/air@latest
```
Config: [.air.toml](.air.toml)

---

## Coding Conventions

### Go

- `gofmt` and `goimports` enforced (VS Code formats on save)
- `golangci-lint` for static analysis
- Error wrapping: use `fmt.Errorf("context: %w", err)` not `errors.New`
- Context is always the first parameter
- Never return bare `error` from use cases; prefer domain errors from `domain/entity/errors.go`
- Test files go alongside source: `tournament_test.go` next to `tournament.go`

### TypeScript / React

- Strict TypeScript (`"strict": true`)
- Prettier for formatting (formats on save)
- ESLint for linting
- No `any` — use proper types or `unknown`
- Custom hooks must start with `use`
- Components are named exports, not default exports (except pages)
- Use `React Query` for ALL server state. Do not use `useState` for data fetched from API

---

## Multi-Tenancy Reminder

**When writing any new repository method:**
- The first WHERE clause must ALWAYS be `tenant_id = <placeholder>`
- The tenantID is extracted from context via `tenant.FromContext(ctx)` in the use case layer
- Repository methods receive tenantID as an explicit parameter — they do NOT call `tenant.FromContext` themselves

---

## Dependency Swapping

To swap the database:
```bash
# .env
AF_DATABASE_DIALECT=mysql   # or sqlite
# No code changes needed
```

To add a new adapter (e.g., Stripe payment):
1. Create `apps/api/internal/adapter/payment/stripe.go` implementing `port/service.PaymentService`
2. Change the instantiation in `infra/di/container.go`
3. No use case or domain code changes

---

## What NOT to Do

- Do NOT import `fiber` or `sqlx` inside `domain/` or `usecase/` packages
- Do NOT write SQL strings outside `adapter/persistence/` (repository impls and dialect methods)
- Do NOT add global state to the frontend — use React Query for server state, Zustand for client state
- Do NOT bypass the tenant middleware by hardcoding a tenantID
- Do NOT create a new DI framework — the manual `Container` struct is intentional
- Do NOT use `interface{}` in Go — use `any` (Go 1.18+) or a typed interface
- Do NOT write `c.Status(...).JSON(...)` for errors in handlers — return `*apierror.APIError`
- Do NOT run CPU-intensive work in the request goroutine — use `container.WorkerPool.Submit()`
- Do NOT use `fmt.Println` or stdlib `log.Printf` in feature code — use `zerolog` (`log.Info()...`)
- Do NOT read `localStorage` for the auth token in components — call `useAuth()` hook instead
- Do NOT hardcode `AuthProviderJWT` or `AuthProviderOIDC` in handlers — the middleware is provider-agnostic
- Do NOT add new auth providers without adding a case in `infra/di/container.go:buildAuthService()`
