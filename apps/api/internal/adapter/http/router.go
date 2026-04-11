package http

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/handler"
	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/http/middleware"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

func NewRouter(
	tenantMW *middleware.TenantMiddleware,
	authMW *middleware.AuthMiddleware,
	tournamentH *handler.TournamentHandler,
	healthH *handler.HealthHandler,
	authH *handler.AuthHandler,
	tenantH *handler.TenantHandler,
	gameH *handler.GameHandler,
	playerH *handler.PlayerHandler,
	teamH *handler.TeamHandler,
	leaderboardH *handler.LeaderboardHandler,
	jamH *handler.JamHandler,
	paymentH *handler.PaymentHandler,
) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "ArenaForge API",
		ErrorHandler: apierror.GlobalErrorHandler,
		ServerHeader: "ArenaForge",
	})

	// ── Global middleware ────────────────────────────────────────────────────
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))
	app.Use(middleware.RequestLogger())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Tenant-ID, X-Request-ID",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		MaxAge:       300,
	}))
	app.Use(compress.New())

	// ── Health probes (no auth, no tenant) ────────────────────────────────────
	app.Get("/healthz", healthH.Liveness)
	app.Get("/readyz", healthH.Readiness)

	// ── API v1 ────────────────────────────────────────────────────────────────
	v1 := app.Group("/api/v1", tenantMW.Handle())

	// Auth endpoints — stricter rate limit (10 req/min)
	auth := v1.Group("/auth", middleware.RateLimiter(10, time.Minute))
	auth.Post("/register", authH.Register)
	auth.Post("/login", authH.Login)
	auth.Post("/logout", authH.Logout)
	auth.Post("/refresh", authH.Refresh)
	auth.Get("/sso/redirect", handler.NotImplemented("GET /auth/sso/redirect"))
	auth.Get("/sso/callback", handler.NotImplemented("GET /auth/sso/callback"))

	// Protected routes — require valid Bearer token
	protected := v1.Group("", authMW.Handle())

	// Auth (protected)
	protected.Get("/auth/me", authH.Me)
	protected.Put("/players/:id/roles", authMW.RequireRole("tenant_admin"), authH.AssignRoles)

	// Tenant management
	tenants := protected.Group("/tenants")
	tenants.Post("/", authMW.RequireRole("super_admin"), tenantH.Create)
	tenants.Get("/me", tenantH.GetMe)
	tenants.Put("/me", authMW.RequireRole("tenant_admin"), tenantH.Update)
	tenants.Put("/me/branding", authMW.RequireRole("tenant_admin"), tenantH.UpdateBranding)
	tenants.Post("/me/api-keys", authMW.RequireRole("tenant_admin"), tenantH.CreateAPIKey)
	tenants.Delete("/me/api-keys/:keyId", authMW.RequireRole("tenant_admin"), tenantH.RevokeAPIKey)

	// FR-06: Tournaments
	tournaments := protected.Group("/tournaments")
	tournaments.Get("/", tournamentH.List)
	tournaments.Post("/", tournamentH.Create)
	tournaments.Get("/:id", tournamentH.GetByID)
	tournaments.Put("/:id", tournamentH.Update)
	tournaments.Delete("/:id", authMW.RequireRole("tenant_admin"), tournamentH.Delete)
	tournaments.Post("/:id/publish", authMW.RequireRole("organizer"), tournamentH.Publish)
	tournaments.Post("/:id/start", authMW.RequireRole("organizer"), tournamentH.Start)
	tournaments.Post("/:id/cancel", authMW.RequireRole("organizer"), tournamentH.Cancel)
	tournaments.Post("/:id/register", tournamentH.Register)
	tournaments.Delete("/:id/register", tournamentH.Withdraw)
	tournaments.Get("/:id/bracket", tournamentH.GetBracket)
	tournaments.Get("/:id/matches", tournamentH.GetMatches)
	tournaments.Get("/:id/matches/:matchId", tournamentH.GetMatch)
	tournaments.Post("/:id/matches/:matchId/score", tournamentH.SubmitScore)
	tournaments.Put("/:id/matches/:matchId/override", authMW.RequireRole("organizer"), tournamentH.OverrideMatch)
	tournaments.Get("/:id/standings", tournamentH.GetStandings)

	// FR-03: Games
	games := protected.Group("/games")
	games.Get("/", gameH.List)
	games.Post("/", authMW.RequireRole("organizer"), gameH.Create)
	games.Get("/:id", gameH.GetByID)
	games.Put("/:id", authMW.RequireRole("organizer"), gameH.Update)
	games.Delete("/:id", authMW.RequireRole("tenant_admin"), gameH.Delete)
	games.Post("/:id/builds", authMW.RequireRole("organizer"), gameH.UploadBuild)
	games.Get("/:id/builds", gameH.ListBuilds)
	games.Put("/:id/builds/:buildId/activate", authMW.RequireRole("organizer"), gameH.ActivateBuild)
	games.Get("/:id/builds/:buildId/url", gameH.GetBuildURL)

	// FR-07: Players
	players := protected.Group("/players")
	players.Get("/me", playerH.GetMe)
	players.Put("/me", playerH.UpdateProfile)
	players.Get("/:id", playerH.GetProfile)
	players.Get("/me/tournaments", playerH.GetMyTournaments)

	// FR-07: Teams
	teams := protected.Group("/teams")
	teams.Post("/", teamH.Create)
	teams.Get("/", teamH.List)
	teams.Get("/:id", teamH.GetByID)
	teams.Put("/:id", teamH.Update)
	teams.Post("/:id/members", teamH.AddMember)
	teams.Delete("/:id/members/:playerId", teamH.RemoveMember)

	// FR-08: Leaderboards
	leaderboards := protected.Group("/leaderboards")
	leaderboards.Get("/game/:gameId", leaderboardH.GameLeaderboard)
	leaderboards.Get("/tournament/:tournamentId", leaderboardH.TournamentLeaderboard)
	leaderboards.Get("/game/:gameId/me", leaderboardH.MyGameRank)
	leaderboards.Get("/tournament/:tournamentId/me", leaderboardH.MyTournamentRank)

	// FR-09/10: Jams
	jams := protected.Group("/jams")
	jams.Post("/", authMW.RequireRole("organizer"), jamH.Create)
	jams.Get("/", jamH.List)
	jams.Get("/:id", jamH.GetByID)
	jams.Put("/:id", authMW.RequireRole("organizer"), jamH.Update)
	jams.Post("/:id/open-submissions", authMW.RequireRole("organizer"), jamH.OpenSubmissions)
	jams.Post("/:id/open-voting", authMW.RequireRole("organizer"), jamH.OpenVoting)
	jams.Post("/:id/close", authMW.RequireRole("organizer"), jamH.Close)
	jams.Post("/:id/cancel", authMW.RequireRole("organizer"), jamH.Cancel)
	jams.Post("/:id/submissions", jamH.Submit)
	jams.Get("/:id/submissions", jamH.ListSubmissions)
	jams.Get("/:id/submissions/:subId", jamH.GetSubmission)
	jams.Post("/:id/submissions/:subId/vote", jamH.Vote)
	jams.Get("/:id/results", jamH.GetResults)
	jams.Post("/:id/submissions/:subId/convert", authMW.RequireRole("organizer"), jamH.ConvertToTournament)

	// FR-11: Payments
	payments := protected.Group("/payments")
	payments.Post("/tournament-entry", paymentH.CreateEntryFee)
	payments.Get("/transactions", authMW.RequireRole("tenant_admin"), paymentH.ListTransactions)
	payments.Get("/transactions/:id", authMW.RequireRole("tenant_admin"), paymentH.GetTransaction)

	// Webhooks (no auth — signature-verified internally)
	webhooks := v1.Group("/webhooks")
	webhooks.Post("/razorpay", paymentH.RazorpayWebhook)
	webhooks.Post("/stripe", paymentH.StripeWebhook)

	return app
}
