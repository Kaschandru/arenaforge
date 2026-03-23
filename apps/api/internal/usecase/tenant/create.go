package tenant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
)

type CreateInput struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	PlanTier string `json:"plan_tier"`
}

type CreateUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewCreateUseCase(tenantRepo portrepo.TenantRepository) *CreateUseCase {
	return &CreateUseCase{tenantRepo: tenantRepo}
}

func (uc *CreateUseCase) Execute(ctx context.Context, input CreateInput) (*entity.Tenant, error) {
	if input.Name == "" || input.Slug == "" {
		return nil, fmt.Errorf("name and slug are required")
	}

	// Check slug uniqueness
	_, err := uc.tenantRepo.GetBySlug(ctx, input.Slug)
	if err == nil {
		return nil, entity.ErrTenantSlugTaken
	}
	if !errors.Is(err, entity.ErrTenantNotFound) {
		return nil, fmt.Errorf("slug check: %w", err)
	}

	plan := entity.PlanTier(input.PlanTier)
	switch plan {
	case entity.PlanFree, entity.PlanPro, entity.PlanBusiness, entity.PlanEnterprise:
	default:
		plan = entity.PlanFree
	}

	now := time.Now().UTC()
	t := &entity.Tenant{
		ID:        uuid.New(),
		Name:      input.Name,
		Slug:      input.Slug,
		PlanTier:  plan,
		IsActive:  true,
		Settings:  map[string]any{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := uc.tenantRepo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create tenant: %w", err)
	}
	return t, nil
}
