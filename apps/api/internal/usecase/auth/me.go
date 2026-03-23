package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type MeUseCase struct {
	playerRepo portrepo.PlayerRepository
}

func NewMeUseCase(playerRepo portrepo.PlayerRepository) *MeUseCase {
	return &MeUseCase{playerRepo: playerRepo}
}

func (uc *MeUseCase) Execute(ctx context.Context, playerID uuid.UUID) (*entity.Player, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("me: tenant ID missing from context")
	}
	player, err := uc.playerRepo.GetByID(ctx, tenantID, playerID)
	if err != nil {
		return nil, fmt.Errorf("me: %w", err)
	}
	return player, nil
}
