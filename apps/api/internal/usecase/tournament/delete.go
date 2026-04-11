package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type DeleteUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewDeleteUseCase(tournamentRepo repository.TournamentRepository) *DeleteUseCase {
	return &DeleteUseCase{tournamentRepo: tournamentRepo}
}

func (uc *DeleteUseCase) Execute(ctx context.Context, id uuid.UUID) error {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if t == nil {
		return entity.ErrTournamentNotFound
	}

	return uc.tournamentRepo.Delete(ctx, tenantID, id)
}
