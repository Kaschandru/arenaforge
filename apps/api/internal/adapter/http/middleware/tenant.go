package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type TenantMiddleware struct {
	tenantRepo repository.TenantRepository
	headerName string
	defaultID  string
}

func NewTenantMiddleware(
	tenantRepo repository.TenantRepository,
	headerName string,
	defaultID string,
) *TenantMiddleware {
	return &TenantMiddleware{
		tenantRepo: tenantRepo,
		headerName: headerName,
		defaultID:  defaultID,
	}
}

func (m *TenantMiddleware) Handle() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tenantIDStr := c.Get(m.headerName)

		if tenantIDStr == "" {
			host := c.Hostname()
			parts := strings.Split(host, ".")
			if len(parts) >= 3 {
				tenantIDStr = parts[0]
			}
		}

		if tenantIDStr == "" {
			tenantIDStr = m.defaultID
		}

		tenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid tenant identifier",
			})
		}

		ctx := tenant.WithTenant(c.UserContext(), tenantID)
		c.SetUserContext(ctx)

		return c.Next()
	}
}
