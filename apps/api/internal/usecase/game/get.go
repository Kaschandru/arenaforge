package game

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetUseCase struct {
	games portrepo.GameRepository
}

func NewGetUseCase(games portrepo.GameRepository) *GetUseCase {
	return &GetUseCase{games: games}
}

func (uc *GetUseCase) Execute(ctx context.Context, id uuid.UUID) (*entity.Game, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	return uc.games.GetByID(ctx, tenantID, id)
}
