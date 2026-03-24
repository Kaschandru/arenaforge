package di

import (
	"fmt"
	"runtime"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	adapterAuth "github.com/arenaforge/arenaforge/apps/api/internal/adapter/auth"
	adapterCache "github.com/arenaforge/arenaforge/apps/api/internal/adapter/cache"
	adapterEvent "github.com/arenaforge/arenaforge/apps/api/internal/adapter/event"
	httphandler "github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/handler"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/middleware"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/migration"
	persistrepo "github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/repository"
	adapterstorage "github.com/arenaforge/arenaforge/apps/api/internal/adapter/storage"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/database"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	ucauth "github.com/arenaforge/arenaforge/apps/api/internal/usecase/auth"
	ucgame "github.com/arenaforge/arenaforge/apps/api/internal/usecase/game"
	uctenant "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tenant"
	ucTournament "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tournament"
	"github.com/arenaforge/arenaforge/apps/api/pkg/worker"
)

// Container holds all wired dependencies.
// This is the ONLY place where concrete implementations are chosen.
// Swapping a database, cache, payment provider, or auth backend means
// changing ONE line here — no use case or domain code changes.
type Container struct {
	DB      *sqlx.DB
	Redis   *redis.Client
	Dialect dialect.Dialect

	// Worker pool for CPU-intensive tasks (bracket generation, leaderboard recalc)
	WorkerPool *worker.Pool

	// Middleware
	TenantMiddleware *middleware.TenantMiddleware
	AuthMiddleware   *middleware.AuthMiddleware

	// Handlers
	TournamentHandler *httphandler.TournamentHandler
	HealthHandler     *httphandler.HealthHandler
	AuthHandler       *httphandler.AuthHandler
	TenantHandler     *httphandler.TenantHandler
	GameHandler       *httphandler.GameHandler

	// Migrator — dialect-aware, SQL files embedded at compile time
	Migrator *migration.Migrator
}

func NewContainer(cfg *config.Config) (*Container, error) {
	c := &Container{}

	// ── Infrastructure ────────────────────────────────────────────────────────

	db, d, err := database.NewConnection(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("db connect: %w", err)
	}
	c.DB = db
	c.Dialect = d

	c.Redis = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Worker pool — one goroutine per CPU core; queue depth = 4x workers
	c.WorkerPool = worker.NewPool(worker.Options{Workers: runtime.NumCPU()})
	c.WorkerPool.Start()

	// ── Driven Adapters ───────────────────────────────────────────────────────

	// Repositories (swap implementations here — interfaces used everywhere else)
	tenantRepo := persistrepo.NewTenantRepository(db, d)
	gameRepo := persistrepo.NewGameRepository(db, d)
	tournamentRepo := persistrepo.NewTournamentRepository(db, d)
	playerRepo := persistrepo.NewPlayerRepository(db, d)

	// Cache
	_ = adapterCache.NewRedisCache(c.Redis)

	// Event bus — swap to redis_bus or nats_bus for production
	eventBus := adapterEvent.NewMemoryBus()

	// Auth service — chosen by AF_AUTH_PROVIDER ("jwt" or "oidc")
	authService, err := buildAuthService(cfg.Auth)
	if err != nil {
		return nil, fmt.Errorf("auth service: %w", err)
	}
	log.Info().Str("provider", authService.Provider()).Msg("auth service initialised")

	// Migrator — picks the correct SQL dialect directory automatically
	c.Migrator = migration.NewMigrator(db, cfg.Database.Dialect)

	// ── Use Cases ─────────────────────────────────────────────────────────────

	createTournamentUC := ucTournament.NewCreateUseCase(tournamentRepo, gameRepo, eventBus)

	// FR-01: Auth
	registerUC    := ucauth.NewRegisterUseCase(playerRepo, authService)
	loginUC       := ucauth.NewLoginUseCase(playerRepo, authService)
	refreshUC     := ucauth.NewRefreshUseCase(playerRepo, authService)
	meUC          := ucauth.NewMeUseCase(playerRepo)
	assignRolesUC := ucauth.NewAssignRolesUseCase(playerRepo)

	// FR-02: Tenant management
	createTenantUC       := uctenant.NewCreateUseCase(tenantRepo)
	getTenantMeUC        := uctenant.NewGetMeUseCase(tenantRepo)
	updateTenantUC       := uctenant.NewUpdateUseCase(tenantRepo)
	updateBrandingUC     := uctenant.NewUpdateBrandingUseCase(tenantRepo)
	createAPIKeyUC       := uctenant.NewCreateAPIKeyUseCase(tenantRepo)
	revokeAPIKeyUC       := uctenant.NewRevokeAPIKeyUseCase(tenantRepo)

	// ── Driving Adapters (HTTP) ───────────────────────────────────────────────

	c.TournamentHandler = httphandler.NewTournamentHandler(createTournamentUC)
	c.HealthHandler = httphandler.NewHealthHandler(db, c.Redis)
	c.AuthHandler = httphandler.NewAuthHandler(registerUC, loginUC, refreshUC, meUC, assignRolesUC)
	c.TenantHandler = httphandler.NewTenantHandler(
		createTenantUC, getTenantMeUC, updateTenantUC,
		updateBrandingUC, createAPIKeyUC, revokeAPIKeyUC,
	)

	// FR-03: Storage
	storageSvc, err := buildStorageService(cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("storage service: %w", err)
	}

	// FR-03: Game use cases
	createGameUC       := ucgame.NewCreateUseCase(gameRepo)
	listGamesUC        := ucgame.NewListUseCase(gameRepo)
	getGameUC          := ucgame.NewGetUseCase(gameRepo)
	updateGameUC       := ucgame.NewUpdateUseCase(gameRepo)
	deleteGameUC       := ucgame.NewDeleteUseCase(gameRepo)
	uploadBuildUC      := ucgame.NewUploadBuildUseCase(gameRepo, storageSvc, cfg.Storage.Bucket)
	listBuildsUC       := ucgame.NewListBuildsUseCase(gameRepo)
	activateBuildUC    := ucgame.NewActivateBuildUseCase(gameRepo)
	getBuildURLUC      := ucgame.NewGetBuildURLUseCase(gameRepo, storageSvc, cfg.Storage.Bucket)

	c.GameHandler = httphandler.NewGameHandler(
		createGameUC, listGamesUC, getGameUC, updateGameUC, deleteGameUC,
		uploadBuildUC, listBuildsUC, activateBuildUC, getBuildURLUC,
	)

	c.TenantMiddleware = middleware.NewTenantMiddleware(
		tenantRepo, cfg.Tenant.Header, cfg.Tenant.DefaultID,
	)
	c.AuthMiddleware = middleware.NewAuthMiddleware(authService)

	return c, nil
}

func buildStorageService(cfg config.StorageConfig) (portservice.StorageService, error) {
	switch cfg.Provider {
	case "local", "":
		localPath := cfg.LocalPath
		if localPath == "" {
			localPath = "./uploads"
		}
		baseURL := cfg.BaseURL
		if baseURL == "" {
			baseURL = "http://localhost:8080/uploads"
		}
		return adapterstorage.NewLocalStorage(localPath, baseURL)
	default:
		// MinIO / S3 — not yet implemented; fall back to local
		localPath := cfg.LocalPath
		if localPath == "" {
			localPath = "./uploads"
		}
		return adapterstorage.NewLocalStorage(localPath, cfg.BaseURL)
	}
}

// buildAuthService selects the correct AuthService based on config.
// To add a new provider: implement portservice.AuthService, add a case here.
func buildAuthService(cfg config.AuthConfig) (portservice.AuthService, error) {
	switch cfg.Provider {
	case portservice.AuthProviderOIDC:
		expiry, _ := time.ParseDuration(cfg.Expiry)
		_ = expiry // OIDC expiry is controlled by the IdP
		return adapterAuth.NewOIDCAuthService(adapterAuth.OIDCConfig{
			IssuerURL:     cfg.OIDCIssuerURL,
			ClientID:      cfg.OIDCClientID,
			JWKSURL:       cfg.OIDCJWKSUrl,
			ClaimPlayerID: cfg.OIDCClaimPlayer,
			ClaimEmail:    cfg.OIDCClaimEmail,
			ClaimRoles:    cfg.OIDCClaimRoles,
		})

	default: // "jwt" or empty — forms login, safe default
		expiry, err := time.ParseDuration(cfg.Expiry)
		if err != nil || expiry == 0 {
			expiry = 24 * time.Hour
		}
		return adapterAuth.NewJWTAuthService(cfg.Secret, expiry), nil
	}
}

func (c *Container) Close() {
	if c.WorkerPool != nil {
		c.WorkerPool.Stop()
	}
	if c.DB != nil {
		_ = c.DB.Close()
	}
	if c.Redis != nil {
		_ = c.Redis.Close()
	}
}
