package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

// NotImplemented returns a handler that responds with 501 and logs the stub route.
// Replace with the real handler once the use case is implemented.
func NotImplemented(route string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Debug().Str("route", route).Msg("stub route hit — not yet implemented")
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "not implemented",
			"route":   route,
		})
	}
}
