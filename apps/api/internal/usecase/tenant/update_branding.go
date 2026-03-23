package tenant

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type UpdateBrandingUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewUpdateBrandingUseCase(tenantRepo portrepo.TenantRepository) *UpdateBrandingUseCase {
	return &UpdateBrandingUseCase{tenantRepo: tenantRepo}
}

func (uc *UpdateBrandingUseCase) Execute(ctx context.Context, branding entity.Branding) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return fmt.Errorf("update_branding: tenant ID missing from context")
	}
	return uc.tenantRepo.UpdateBranding(ctx, tenantID, branding)
}
