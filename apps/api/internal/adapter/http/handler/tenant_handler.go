package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	uctenant "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tenant"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

// TenantHandler handles /api/v1/tenants endpoints.
type TenantHandler struct {
	createUC          *uctenant.CreateUseCase
	getMeUC           *uctenant.GetMeUseCase
	updateUC          *uctenant.UpdateUseCase
	updateBrandingUC  *uctenant.UpdateBrandingUseCase
	createAPIKeyUC    *uctenant.CreateAPIKeyUseCase
	revokeAPIKeyUC    *uctenant.RevokeAPIKeyUseCase
}

func NewTenantHandler(
	createUC *uctenant.CreateUseCase,
	getMeUC *uctenant.GetMeUseCase,
	updateUC *uctenant.UpdateUseCase,
	updateBrandingUC *uctenant.UpdateBrandingUseCase,
	createAPIKeyUC *uctenant.CreateAPIKeyUseCase,
	revokeAPIKeyUC *uctenant.RevokeAPIKeyUseCase,
) *TenantHandler {
	return &TenantHandler{
		createUC:         createUC,
		getMeUC:          getMeUC,
		updateUC:         updateUC,
		updateBrandingUC: updateBrandingUC,
		createAPIKeyUC:   createAPIKeyUC,
		revokeAPIKeyUC:   revokeAPIKeyUC,
	}
}

// Create godoc
// POST /api/v1/tenants
// Requires super_admin role. Creates a new tenant.
func (h *TenantHandler) Create(c *fiber.Ctx) error {
	var input uctenant.CreateInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	t, err := h.createUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrTenantSlugTaken) {
			return apierror.Conflict("slug already in use")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(t)
}

// GetMe godoc
// GET /api/v1/tenants/me
// Returns the current tenant resolved from the request context.
func (h *TenantHandler) GetMe(c *fiber.Ctx) error {
	t, err := h.getMeUC.Execute(c.UserContext())
	if err != nil {
		if errors.Is(err, entity.ErrTenantNotFound) {
			return apierror.NotFound("tenant")
		}
		return apierror.Internal()
	}
	return c.JSON(t)
}

// Update godoc
// PUT /api/v1/tenants/me
// Body: { "name": "...", "slug": "...", "domain": "..." }
// Requires tenant_admin role.
func (h *TenantHandler) Update(c *fiber.Ctx) error {
	var input uctenant.UpdateInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	t, err := h.updateUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrTenantSlugTaken) {
			return apierror.Conflict("slug already in use")
		}
		if errors.Is(err, entity.ErrTenantNotFound) {
			return apierror.NotFound("tenant")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(t)
}

// UpdateBranding godoc
// PUT /api/v1/tenants/me/branding
// Body: { "logo_url": "...", "primary_color": "#...", ... }
// Requires tenant_admin role.
func (h *TenantHandler) UpdateBranding(c *fiber.Ctx) error {
	var branding entity.Branding
	if err := c.BodyParser(&branding); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if err := h.updateBrandingUC.Execute(c.UserContext(), branding); err != nil {
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// CreateAPIKey godoc
// POST /api/v1/tenants/me/api-keys
// Body: { "name": "production key" }
// Requires tenant_admin role. The raw key is returned once and cannot be retrieved again.
func (h *TenantHandler) CreateAPIKey(c *fiber.Ctx) error {
	var input uctenant.CreateAPIKeyInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	out, err := h.createAPIKeyUC.Execute(c.UserContext(), input)
	if err != nil {
		return apierror.BadRequest(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":         out.Key.ID.String(),
		"name":       out.Key.Name,
		"key_prefix": out.Key.KeyPrefix,
		"raw_key":    out.RawKey, // shown once only
		"created_at": out.Key.CreatedAt,
	})
}

// RevokeAPIKey godoc
// DELETE /api/v1/tenants/me/api-keys/:keyId
// Requires tenant_admin role.
func (h *TenantHandler) RevokeAPIKey(c *fiber.Ctx) error {
	keyID, err := parseUUID(c.Params("keyId"))
	if err != nil {
		return apierror.BadRequest("invalid key id")
	}
	if err := h.revokeAPIKeyUC.Execute(c.UserContext(), keyID); err != nil {
		if errors.Is(err, entity.ErrAPIKeyNotFound) {
			return apierror.NotFound("api key")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}
