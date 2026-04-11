package team

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListUseCase struct {
	teams portrepo.TeamRepository
}

func NewListUseCase(teams portrepo.TeamRepository) *ListUseCase {
	return &ListUseCase{teams: teams}
}

func (uc *ListUseCase) Execute(ctx context.Context, limit, offset int) ([]*entity.Team, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	return uc.teams.List(ctx, tenantID, limit, offset)
}
