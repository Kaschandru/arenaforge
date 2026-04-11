package player

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetProfileUseCase struct {
	players portrepo.PlayerRepository
}

func NewGetProfileUseCase(players portrepo.PlayerRepository) *GetProfileUseCase {
	return &GetProfileUseCase{players: players}
}

func (uc *GetProfileUseCase) Execute(ctx context.Context, playerID uuid.UUID) (*entity.Player, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	return uc.players.GetByID(ctx, tenantID, playerID)
}
