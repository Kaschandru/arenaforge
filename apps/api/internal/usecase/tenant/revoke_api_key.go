package tenant

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type RevokeAPIKeyUseCase struct {
	tenantRepo portrepo.TenantRepository
}

func NewRevokeAPIKeyUseCase(tenantRepo portrepo.TenantRepository) *RevokeAPIKeyUseCase {
	return &RevokeAPIKeyUseCase{tenantRepo: tenantRepo}
}

func (uc *RevokeAPIKeyUseCase) Execute(ctx context.Context, keyID uuid.UUID) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return fmt.Errorf("revoke_api_key: tenant ID missing from context")
	}
	return uc.tenantRepo.RevokeAPIKey(ctx, tenantID, keyID)
}
