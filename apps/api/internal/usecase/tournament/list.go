package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListOutput struct {
	Result *pagination.Result[entity.Tournament]
}

type ListUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewListUseCase(tournamentRepo repository.TournamentRepository) *ListUseCase {
	return &ListUseCase{tournamentRepo: tournamentRepo}
}

func (uc *ListUseCase) Execute(ctx context.Context, filter repository.TournamentFilter, page pagination.Params) (*ListOutput, error) {
	tenantID := tenant.FromContext(ctx)

	result, err := uc.tournamentRepo.List(ctx, tenantID, filter, page)
	if err != nil {
		return nil, err
	}

	return &ListOutput{Result: result}, nil
}
