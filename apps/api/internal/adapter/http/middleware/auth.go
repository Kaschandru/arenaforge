package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"

	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

// AuthMiddleware validates Bearer tokens issued by any AuthService provider
// (JWT for forms login, OIDC for SSO). The provider is chosen in container.go —
// no middleware code changes are needed when switching auth backends.
type AuthMiddleware struct {
	authService portservice.AuthService
}

func NewAuthMiddleware(authService portservice.AuthService) *AuthMiddleware {
	return &AuthMiddleware{authService: authService}
}

// Handle returns the Fiber handler that enforces authentication.
// On success it stores claims in fiber.Locals("claims") for handlers to use.
func (m *AuthMiddleware) Handle() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return apierror.Unauthorized("authorization header required")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return apierror.Unauthorized("authorization header must be 'Bearer <token>'")
		}

		claims, err := m.authService.ValidateToken(c.UserContext(), parts[1])
		if err != nil {
			log.Warn().
				Str("request_id", c.Locals("request_id").(string)).
				Str("provider", m.authService.Provider()).
				Err(err).
				Msg("auth: token validation failed")
			return apierror.Unauthorized("invalid or expired token")
		}

		c.Locals("claims", claims)
		c.Locals("player_id", claims.PlayerID.String())
		return c.Next()
	}
}

// RequireRole returns a Fiber handler that enforces role-based access control.
// Must be placed AFTER Handle() in the route chain.
//
//	tournaments.Delete("/:id", authMW.Handle(), authMW.RequireRole("admin"), handler.Delete)
func (m *AuthMiddleware) RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(*portservice.Claims)
		if !ok || claims == nil {
			return apierror.Unauthorized("missing claims — place Handle() before RequireRole()")
		}
		if !claims.HasRole(role) {
			return apierror.Forbidden("role '" + role + "' required")
		}
		return c.Next()
	}
}
