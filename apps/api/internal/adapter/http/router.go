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

// NewRouter builds the Fiber application with the full middleware stack and all routes.
//
// Middleware order (outermost → innermost):
//  1. Recover — catches panics, logs them, returns 500 via GlobalErrorHandler
//  2. RequestLogger — assigns X-Request-ID, emits structured zerolog entry on completion
//  3. CORS — sets Access-Control headers
//  4. Compress — gzip response bodies
//  5. RateLimiter (auth routes) — 10 req/min per IP to slow brute-force
//  6. TenantMiddleware — resolves tenant from header / subdomain
//  7. AuthMiddleware — validates Bearer token (JWT or OIDC)
func NewRouter(
	tenantMW *middleware.TenantMiddleware,
	authMW *middleware.AuthMiddleware,
	tournamentH *handler.TournamentHandler,
	healthH *handler.HealthHandler,
	authH *handler.AuthHandler,
	tenantH *handler.TenantHandler,
	gameH *handler.GameHandler,
) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "ArenaForge API",
		// All error responses flow through GlobalErrorHandler — never write error
		// JSON directly in handlers; just return an *apierror.APIError.
		ErrorHandler: apierror.GlobalErrorHandler,
		// Hide Go version from Server header
		ServerHeader: "ArenaForge",
	})

	// ── Global middleware ────────────────────────────────────────────────────

	// 1. Recover — must be first so panics in other middleware are caught
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// 2. Structured request logger (assigns X-Request-ID)
	app.Use(middleware.RequestLogger())

	// 3. CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Tenant-ID, X-Request-ID",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		MaxAge:       300,
	}))

	// 4. Response compression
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
	// SSO flow — redirect to IdP, handle callback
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

	tournaments := protected.Group("/tournaments")
	tournaments.Get("/", tournamentH.List)
	tournaments.Post("/", tournamentH.Create)
	tournaments.Get("/:id", tournamentH.GetByID)
	tournaments.Put("/:id", handler.NotImplemented("PUT /tournaments/:id"))
	tournaments.Delete("/:id", authMW.RequireRole("admin"), handler.NotImplemented("DELETE /tournaments/:id"))
	tournaments.Post("/:id/join", handler.NotImplemented("POST /tournaments/:id/join"))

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

	leaderboard := protected.Group("/leaderboards")
	leaderboard.Get("/:gameId", handler.NotImplemented("GET /leaderboards/:gameId"))

	jams := protected.Group("/jams")
	jams.Get("/", handler.NotImplemented("GET /jams"))
	jams.Post("/", authMW.RequireRole("admin"), handler.NotImplemented("POST /jams"))
	jams.Post("/:id/submit", handler.NotImplemented("POST /jams/:id/submit"))

	return app
}
