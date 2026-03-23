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

func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 3*time.Second)
	defer cancel()

	checks := fiber.Map{}

	if err := h.db.PingContext(ctx); err != nil {
		checks["database"] = "unhealthy"
		return c.Status(503).JSON(fiber.Map{"status": "not_ready", "checks": checks})
	}
	checks["database"] = "healthy"

	if err := h.redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = "unhealthy"
		return c.Status(503).JSON(fiber.Map{"status": "not_ready", "checks": checks})
	}
	checks["redis"] = "healthy"

	return c.JSON(fiber.Map{"status": "ready", "checks": checks})
}
