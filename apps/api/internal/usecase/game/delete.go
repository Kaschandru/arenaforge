package game

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type DeleteUseCase struct {
	games portrepo.GameRepository
}

func NewDeleteUseCase(games portrepo.GameRepository) *DeleteUseCase {
	return &DeleteUseCase{games: games}
}

func (uc *DeleteUseCase) Execute(ctx context.Context, id uuid.UUID) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return entity.ErrUnauthorized
	}
	if _, err := uc.games.GetByID(ctx, tenantID, id); err != nil {
		return err
	}
	return uc.games.Delete(ctx, tenantID, id)
}
