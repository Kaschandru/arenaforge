package team

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type RemoveMemberInput struct {
	TeamID    uuid.UUID
	PlayerID  uuid.UUID
	CaptainID uuid.UUID // the requesting player, must be captain
}

type RemoveMemberUseCase struct {
	teams portrepo.TeamRepository
}

func NewRemoveMemberUseCase(teams portrepo.TeamRepository) *RemoveMemberUseCase {
	return &RemoveMemberUseCase{teams: teams}
}

func (uc *RemoveMemberUseCase) Execute(ctx context.Context, in RemoveMemberInput) error {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return entity.ErrUnauthorized
	}

	t, err := uc.teams.GetByID(ctx, tenantID, in.TeamID)
	if err != nil {
		return err
	}

	// Only the captain can remove members
	if t.CaptainID != in.CaptainID {
		return entity.ErrForbidden
	}

	// Cannot remove the captain
	if in.PlayerID == t.CaptainID {
		return entity.ErrForbidden
	}

	return uc.teams.RemoveMember(ctx, in.TeamID, in.PlayerID)
}
