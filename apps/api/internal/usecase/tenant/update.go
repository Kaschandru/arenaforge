package tenant

import (
	"context"
	"errors"
	"fmt"
	"time"

	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

type UpdateInput struct {
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Domain string `json:"domain"`
}

type UpdateUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewUpdateUseCase(tenantRepo portrepo.TenantRepository) *UpdateUseCase {
	return &UpdateUseCase{tenantRepo: tenantRepo}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, input UpdateInput) (*entity.Tenant, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("update: tenant ID missing from context")
	}

	t, err := uc.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("update: %w", err)
	}

	// If slug is changing, ensure it is not taken by another tenant
	if input.Slug != "" && input.Slug != t.Slug {
		existing, err := uc.tenantRepo.GetBySlug(ctx, input.Slug)
		if err == nil && existing.ID != tenantID {
			return nil, entity.ErrTenantSlugTaken
		}
		if err != nil && !errors.Is(err, entity.ErrTenantNotFound) {
			return nil, fmt.Errorf("slug check: %w", err)
		}
		t.Slug = input.Slug
	}
	if input.Name != "" {
		t.Name = input.Name
	}
	if input.Domain != "" {
		t.Domain = input.Domain
	}
	t.UpdatedAt = time.Now().UTC()

	if err := uc.tenantRepo.Update(ctx, t); err != nil {
		return nil, fmt.Errorf("update tenant: %w", err)
	}
	return t, nil
}
