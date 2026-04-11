package team

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetUseCase struct {
	teams portrepo.TeamRepository
}

func NewGetUseCase(teams portrepo.TeamRepository) *GetUseCase {
	return &GetUseCase{teams: teams}
}

type GetOutput struct {
	Team    *entity.Team
	Members []*entity.TeamMember
}

func (uc *GetUseCase) Execute(ctx context.Context, id uuid.UUID) (GetOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return GetOutput{}, entity.ErrUnauthorized
	}

	t, err := uc.teams.GetByID(ctx, tenantID, id)
	if err != nil {
		return GetOutput{}, err
	}

	members, err := uc.teams.ListMembers(ctx, t.ID)
	if err != nil {
		return GetOutput{}, err
	}

	return GetOutput{Team: t, Members: members}, nil
}
