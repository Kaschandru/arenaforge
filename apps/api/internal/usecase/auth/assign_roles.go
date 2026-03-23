package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

// ValidRoles lists the roles that can be assigned within a tenant.
var ValidRoles = map[string]bool{
	"super_admin":   true,
	"tenant_admin":  true,
	"organizer":     true,
	"player":        true,
}

type AssignRolesInput struct {
	PlayerID uuid.UUID `json:"playerId"`
	Roles    []string  `json:"roles"`
}

type AssignRolesUseCase struct {
	playerRepo portrepo.PlayerRepository
}

func NewAssignRolesUseCase(playerRepo portrepo.PlayerRepository) *AssignRolesUseCase {
	return &AssignRolesUseCase{playerRepo: playerRepo}
}

func (uc *AssignRolesUseCase) Execute(ctx context.Context, input AssignRolesInput) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return fmt.Errorf("assign_roles: tenant ID missing from context")
	}

	if len(input.Roles) == 0 {
		return fmt.Errorf("at least one role is required")
	}
	for _, r := range input.Roles {
		if !ValidRoles[r] {
			return fmt.Errorf("invalid role %q: must be one of super_admin, tenant_admin, organizer, player", r)
		}
	}

	return uc.playerRepo.UpdateRoles(ctx, tenantID, input.PlayerID, input.Roles)
}
