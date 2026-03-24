package game

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ActivateBuildUseCase struct {
	games portrepo.GameRepository
}

func NewActivateBuildUseCase(games portrepo.GameRepository) *ActivateBuildUseCase {
	return &ActivateBuildUseCase{games: games}
}

func (uc *ActivateBuildUseCase) Execute(ctx context.Context, gameID, buildID uuid.UUID) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return entity.ErrUnauthorized
	}
	if _, err := uc.games.GetByID(ctx, tenantID, gameID); err != nil {
		return err
	}
	if _, err := uc.games.GetBuild(ctx, gameID, buildID); err != nil {
		return err
	}
	return uc.games.SetActiveBuild(ctx, tenantID, gameID, buildID)
}
