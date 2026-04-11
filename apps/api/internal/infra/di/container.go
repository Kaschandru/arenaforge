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
	adapterpayment "github.com/arenaforge/arenaforge/apps/api/internal/adapter/payment"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/migration"
	persistrepo "github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/repository"
	adapterstorage "github.com/arenaforge/arenaforge/apps/api/internal/adapter/storage"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/database"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	ucauth "github.com/arenaforge/arenaforge/apps/api/internal/usecase/auth"
	ucgame "github.com/arenaforge/arenaforge/apps/api/internal/usecase/game"
	ucjam "github.com/arenaforge/arenaforge/apps/api/internal/usecase/jam"
	ucleaderboard "github.com/arenaforge/arenaforge/apps/api/internal/usecase/leaderboard"
	ucpayment "github.com/arenaforge/arenaforge/apps/api/internal/usecase/payment"
	ucplayer "github.com/arenaforge/arenaforge/apps/api/internal/usecase/player"
	ucteam "github.com/arenaforge/arenaforge/apps/api/internal/usecase/team"
	uctenant "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tenant"
	ucTournament "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tournament"
	"github.com/arenaforge/arenaforge/apps/api/pkg/worker"
)

// Container holds all wired dependencies.
type Container struct {
	DB      *sqlx.DB
	Redis   *redis.Client
	Dialect dialect.Dialect

	WorkerPool *worker.Pool

	// Middleware
	TenantMiddleware *middleware.TenantMiddleware
	AuthMiddleware   *middleware.AuthMiddleware

	// Handlers
	TournamentHandler  *httphandler.TournamentHandler
	HealthHandler      *httphandler.HealthHandler
	AuthHandler        *httphandler.AuthHandler
	TenantHandler      *httphandler.TenantHandler
	GameHandler        *httphandler.GameHandler
	PlayerHandler      *httphandler.PlayerHandler
	TeamHandler        *httphandler.TeamHandler
	LeaderboardHandler *httphandler.LeaderboardHandler
	JamHandler         *httphandler.JamHandler
	PaymentHandler     *httphandler.PaymentHandler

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

	c.WorkerPool = worker.NewPool(worker.Options{Workers: runtime.NumCPU()})
	c.WorkerPool.Start()

	// ── Driven Adapters ───────────────────────────────────────────────────────

	tenantRepo := persistrepo.NewTenantRepository(db, d)
	gameRepo := persistrepo.NewGameRepository(db, d)
	tournamentRepo := persistrepo.NewTournamentRepository(db, d)
	playerRepo := persistrepo.NewPlayerRepository(db, d)
	matchRepo := persistrepo.NewMatchRepository(db, d)
	registrationRepo := persistrepo.NewRegistrationRepository(db, d)
	teamRepo := persistrepo.NewTeamRepository(db, d)
	leaderboardRepo := persistrepo.NewLeaderboardRepository(db, d)
	jamRepo := persistrepo.NewJamRepository(db, d)
	transactionRepo := persistrepo.NewTransactionRepository(db, d)

	_ = adapterCache.NewRedisCache(c.Redis)
	eventBus := adapterEvent.NewMemoryBus()

	authService, err := buildAuthService(cfg.Auth)
	if err != nil {
		return nil, fmt.Errorf("auth service: %w", err)
	}
	log.Info().Str("provider", authService.Provider()).Msg("auth service initialised")

	paymentSvc := adapterpayment.NewStubPaymentService()

	c.Migrator = migration.NewMigrator(db, cfg.Database.Dialect)

	// ── Use Cases ─────────────────────────────────────────────────────────────

	// FR-06: Tournament
	createTournamentUC := ucTournament.NewCreateUseCase(tournamentRepo, gameRepo, eventBus)
	listTournamentUC := ucTournament.NewListUseCase(tournamentRepo)
	getTournamentUC := ucTournament.NewGetUseCase(tournamentRepo)
	updateTournamentUC := ucTournament.NewUpdateUseCase(tournamentRepo)
	deleteTournamentUC := ucTournament.NewDeleteUseCase(tournamentRepo)
	publishTournamentUC := ucTournament.NewPublishUseCase(tournamentRepo)
	startTournamentUC := ucTournament.NewStartUseCase(tournamentRepo, registrationRepo, matchRepo)
	cancelTournamentUC := ucTournament.NewCancelUseCase(tournamentRepo)
	registerTournamentUC := ucTournament.NewRegisterUseCase(tournamentRepo, registrationRepo)
	withdrawTournamentUC := ucTournament.NewWithdrawUseCase(tournamentRepo, registrationRepo)
	getBracketUC := ucTournament.NewGetBracketUseCase(tournamentRepo, matchRepo)
	submitScoreUC := ucTournament.NewSubmitScoreUseCase(tournamentRepo, matchRepo)
	overrideMatchUC := ucTournament.NewOverrideMatchUseCase(tournamentRepo, matchRepo)
	getStandingsUC := ucTournament.NewGetStandingsUseCase(tournamentRepo, matchRepo)

	// FR-01: Auth
	registerUC := ucauth.NewRegisterUseCase(playerRepo, authService)
	loginUC := ucauth.NewLoginUseCase(playerRepo, authService)
	refreshUC := ucauth.NewRefreshUseCase(playerRepo, authService)
	meUC := ucauth.NewMeUseCase(playerRepo)
	assignRolesUC := ucauth.NewAssignRolesUseCase(playerRepo)

	// FR-02: Tenant
	createTenantUC := uctenant.NewCreateUseCase(tenantRepo)
	getTenantMeUC := uctenant.NewGetMeUseCase(tenantRepo)
	updateTenantUC := uctenant.NewUpdateUseCase(tenantRepo)
	updateBrandingUC := uctenant.NewUpdateBrandingUseCase(tenantRepo)
	createAPIKeyUC := uctenant.NewCreateAPIKeyUseCase(tenantRepo)
	revokeAPIKeyUC := uctenant.NewRevokeAPIKeyUseCase(tenantRepo)

	// FR-03: Storage + Game
	storageSvc, err := buildStorageService(cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("storage service: %w", err)
	}
	createGameUC := ucgame.NewCreateUseCase(gameRepo)
	listGamesUC := ucgame.NewListUseCase(gameRepo)
	getGameUC := ucgame.NewGetUseCase(gameRepo)
	updateGameUC := ucgame.NewUpdateUseCase(gameRepo)
	deleteGameUC := ucgame.NewDeleteUseCase(gameRepo)
	uploadBuildUC := ucgame.NewUploadBuildUseCase(gameRepo, storageSvc, cfg.Storage.Bucket)
	listBuildsUC := ucgame.NewListBuildsUseCase(gameRepo)
	activateBuildUC := ucgame.NewActivateBuildUseCase(gameRepo)
	getBuildURLUC := ucgame.NewGetBuildURLUseCase(gameRepo, storageSvc, cfg.Storage.Bucket)

	// FR-07: Player
	getProfileUC := ucplayer.NewGetProfileUseCase(playerRepo)
	updateProfileUC := ucplayer.NewUpdateProfileUseCase(playerRepo)
	getPlayerTournamentsUC := ucplayer.NewGetTournamentsUseCase(playerRepo, tournamentRepo)

	// FR-07: Team
	createTeamUC := ucteam.NewCreateUseCase(teamRepo, playerRepo)
	listTeamsUC := ucteam.NewListUseCase(teamRepo)
	getTeamUC := ucteam.NewGetUseCase(teamRepo)
	updateTeamUC := ucteam.NewUpdateUseCase(teamRepo)
	addMemberUC := ucteam.NewAddMemberUseCase(teamRepo, playerRepo)
	removeMemberUC := ucteam.NewRemoveMemberUseCase(teamRepo)

	// FR-08: Leaderboard
	gameLeaderboardUC := ucleaderboard.NewGetGameLeaderboardUseCase(leaderboardRepo)
	tournamentLeaderboardUC := ucleaderboard.NewGetTournamentLeaderboardUseCase(leaderboardRepo)
	myRankUC := ucleaderboard.NewGetMyRankUseCase(leaderboardRepo)

	// FR-09: Jam
	createJamUC := ucjam.NewCreateUseCase(jamRepo, eventBus)
	listJamsUC := ucjam.NewListUseCase(jamRepo)
	getJamUC := ucjam.NewGetUseCase(jamRepo)
	updateJamUC := ucjam.NewUpdateUseCase(jamRepo)
	openSubmissionsUC := ucjam.NewOpenSubmissionsUseCase(jamRepo, eventBus)
	openVotingUC := ucjam.NewOpenVotingUseCase(jamRepo, eventBus)
	closeJamUC := ucjam.NewCloseUseCase(jamRepo, eventBus)
	cancelJamUC := ucjam.NewCancelUseCase(jamRepo, eventBus)
	submitJamUC := ucjam.NewSubmitUseCase(jamRepo)
	listSubmissionsUC := ucjam.NewListSubmissionsUseCase(jamRepo)
	voteJamUC := ucjam.NewVoteUseCase(jamRepo)
	getResultsUC := ucjam.NewGetResultsUseCase(jamRepo)
	convertToTournamentUC := ucjam.NewConvertToTournamentUseCase(jamRepo, tournamentRepo)

	// FR-11: Payment
	createEntryFeeUC := ucpayment.NewCreateEntryFeeUseCase(transactionRepo, tournamentRepo, paymentSvc)
	handleWebhookUC := ucpayment.NewHandleWebhookUseCase(transactionRepo, paymentSvc, eventBus)
	listTransactionsUC := ucpayment.NewListTransactionsUseCase(transactionRepo)
	getTransactionUC := ucpayment.NewGetTransactionUseCase(transactionRepo)

	// ── Driving Adapters (HTTP) ───────────────────────────────────────────────

	c.TournamentHandler = httphandler.NewTournamentHandler(
		createTournamentUC, listTournamentUC, getTournamentUC,
		updateTournamentUC, deleteTournamentUC, publishTournamentUC,
		startTournamentUC, cancelTournamentUC, registerTournamentUC,
		withdrawTournamentUC, getBracketUC, submitScoreUC,
		overrideMatchUC, getStandingsUC,
	)
	c.HealthHandler = httphandler.NewHealthHandler(db, c.Redis)
	c.AuthHandler = httphandler.NewAuthHandler(registerUC, loginUC, refreshUC, meUC, assignRolesUC)
	c.TenantHandler = httphandler.NewTenantHandler(
		createTenantUC, getTenantMeUC, updateTenantUC,
		updateBrandingUC, createAPIKeyUC, revokeAPIKeyUC,
	)
	c.GameHandler = httphandler.NewGameHandler(
		createGameUC, listGamesUC, getGameUC, updateGameUC, deleteGameUC,
		uploadBuildUC, listBuildsUC, activateBuildUC, getBuildURLUC,
	)
	c.PlayerHandler = httphandler.NewPlayerHandler(getProfileUC, updateProfileUC, getPlayerTournamentsUC)
	c.TeamHandler = httphandler.NewTeamHandler(createTeamUC, listTeamsUC, getTeamUC, updateTeamUC, addMemberUC, removeMemberUC)
	c.LeaderboardHandler = httphandler.NewLeaderboardHandler(gameLeaderboardUC, tournamentLeaderboardUC, myRankUC)
	c.JamHandler = httphandler.NewJamHandler(
		createJamUC, listJamsUC, getJamUC, updateJamUC,
		openSubmissionsUC, openVotingUC, closeJamUC, cancelJamUC,
		submitJamUC, listSubmissionsUC, voteJamUC, getResultsUC,
		convertToTournamentUC,
	)
	c.PaymentHandler = httphandler.NewPaymentHandler(createEntryFeeUC, handleWebhookUC, listTransactionsUC, getTransactionUC)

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
		localPath := cfg.LocalPath
		if localPath == "" {
			localPath = "./uploads"
		}
		return adapterstorage.NewLocalStorage(localPath, cfg.BaseURL)
	}
}

func buildAuthService(cfg config.AuthConfig) (portservice.AuthService, error) {
	switch cfg.Provider {
	case portservice.AuthProviderOIDC:
		expiry, _ := time.ParseDuration(cfg.Expiry)
		_ = expiry
		return adapterAuth.NewOIDCAuthService(adapterAuth.OIDCConfig{
			IssuerURL:     cfg.OIDCIssuerURL,
			ClientID:      cfg.OIDCClientID,
			JWKSURL:       cfg.OIDCJWKSUrl,
			ClaimPlayerID: cfg.OIDCClaimPlayer,
			ClaimEmail:    cfg.OIDCClaimEmail,
			ClaimRoles:    cfg.OIDCClaimRoles,
		})
	default:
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
