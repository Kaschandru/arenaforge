package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CancelOutput struct {
	Tournament *entity.Tournament
}

type CancelUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewCancelUseCase(tournamentRepo repository.TournamentRepository) *CancelUseCase {
	return &CancelUseCase{tournamentRepo: tournamentRepo}
}

func (uc *CancelUseCase) Execute(ctx context.Context, id uuid.UUID) (*CancelOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	if err := t.Cancel(); err != nil {
		return nil, err
	}

	if err := uc.tournamentRepo.Update(ctx, t); err != nil {
		return nil, err
	}

	return &CancelOutput{Tournament: t}, nil
}
