package server

import (
	"github.com/gofiber/fiber/v2"

	httpAdapter "github.com/arenaforge/arenaforge/apps/api/internal/adapter/http"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/di"
)

func New(cfg *config.Config, container *di.Container) *fiber.App {
	return httpAdapter.NewRouter(
		container.TenantMiddleware,
		container.AuthMiddleware,
		container.TournamentHandler,
		container.HealthHandler,
		container.AuthHandler,
		container.TenantHandler,
		container.GameHandler,
		container.PlayerHandler,
		container.TeamHandler,
		container.LeaderboardHandler,
		container.JamHandler,
		container.PaymentHandler,
	)
}
