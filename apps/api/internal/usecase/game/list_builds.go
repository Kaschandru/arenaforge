package game

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListBuildsUseCase struct {
	games portrepo.GameRepository
}

func NewListBuildsUseCase(games portrepo.GameRepository) *ListBuildsUseCase {
	return &ListBuildsUseCase{games: games}
}

func (uc *ListBuildsUseCase) Execute(ctx context.Context, gameID uuid.UUID) ([]*entity.GameBuild, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	// Verify game belongs to tenant.
	if _, err := uc.games.GetByID(ctx, tenantID, gameID); err != nil {
		return nil, err
	}
	return uc.games.ListBuilds(ctx, gameID)
}
