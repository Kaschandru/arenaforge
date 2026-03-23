package tenant

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetMeUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewGetMeUseCase(tenantRepo portrepo.TenantRepository) *GetMeUseCase {
	return &GetMeUseCase{tenantRepo: tenantRepo}
}

func (uc *GetMeUseCase) Execute(ctx context.Context) (*entity.Tenant, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("get_me: tenant ID missing from context")
	}
	t, err := uc.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get_me: %w", err)
	}
	return t, nil
}
