package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const RequestIDHeader = "X-Request-ID"

// RequestLogger returns a Fiber middleware that:
//   - Assigns a unique X-Request-ID to every request (or propagates the caller's)
//   - Emits a structured zerolog entry on completion with method, path, status,
//     latency, tenant_id, and request_id
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Assign or propagate request ID
		reqID := c.Get(RequestIDHeader)
		if reqID == "" {
			reqID = uuid.New().String()
		}
		c.Set(RequestIDHeader, reqID)
		c.Locals("request_id", reqID)

		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		status := c.Response().StatusCode()
		tenantID, _ := c.Locals("tenant_id").(string)

		evt := log.Info()
		if status >= 500 {
			evt = log.Error()
		} else if status >= 400 {
			evt = log.Warn()
		}

		evt.
			Str("request_id", reqID).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Dur("latency", latency).
			Str("ip", c.IP()).
			Str("tenant_id", tenantID).
			Msg("request")

		return err
	}
}
