package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type GetOutput struct {
	Tournament *entity.Tournament
}

type GetUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewGetUseCase(tournamentRepo repository.TournamentRepository) *GetUseCase {
	return &GetUseCase{tournamentRepo: tournamentRepo}
}

func (uc *GetUseCase) Execute(ctx context.Context, id uuid.UUID) (*GetOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	return &GetOutput{Tournament: t}, nil
}
