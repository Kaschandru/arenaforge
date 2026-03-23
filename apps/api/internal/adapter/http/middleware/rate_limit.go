package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimiter returns a Fiber middleware that limits requests per IP.
// auth endpoints use a stricter limit to slow brute-force attacks.
func RateLimiter(max int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Key on IP + tenant for more granular control
			tenantID, _ := c.Locals("tenant_id").(string)
			return c.IP() + ":" + tenantID
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"message":    "too many requests",
				"request_id": c.Locals("request_id"),
			})
		},
	})
}
