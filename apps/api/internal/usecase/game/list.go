package game

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListOutput struct {
	Result *pagination.Result[entity.Game]
}

type ListUseCase struct {
	games portrepo.GameRepository
}

func NewListUseCase(games portrepo.GameRepository) *ListUseCase {
	return &ListUseCase{games: games}
}

func (uc *ListUseCase) Execute(ctx context.Context, page pagination.Params) (ListOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return ListOutput{}, entity.ErrUnauthorized
	}
	result, err := uc.games.List(ctx, tenantID, page)
	if err != nil {
		return ListOutput{}, err
	}
	return ListOutput{Result: result}, nil
}
