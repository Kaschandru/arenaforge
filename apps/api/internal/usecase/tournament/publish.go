package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type PublishOutput struct {
	Tournament *entity.Tournament
}

type PublishUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewPublishUseCase(tournamentRepo repository.TournamentRepository) *PublishUseCase {
	return &PublishUseCase{tournamentRepo: tournamentRepo}
}

func (uc *PublishUseCase) Execute(ctx context.Context, id uuid.UUID) (*PublishOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	if err := t.Publish(); err != nil {
		return nil, err
	}

	if err := uc.tournamentRepo.Update(ctx, t); err != nil {
		return nil, err
	}

	return &PublishOutput{Tournament: t}, nil
}
