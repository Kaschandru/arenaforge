package team

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type AddMemberInput struct {
	TeamID    uuid.UUID
	PlayerID  uuid.UUID
	Role      string
	CaptainID uuid.UUID // the requesting player, must be captain
}

type AddMemberUseCase struct {
	teams   portrepo.TeamRepository
	players portrepo.PlayerRepository
}

func NewAddMemberUseCase(teams portrepo.TeamRepository, players portrepo.PlayerRepository) *AddMemberUseCase {
	return &AddMemberUseCase{teams: teams, players: players}
}

func (uc *AddMemberUseCase) Execute(ctx context.Context, in AddMemberInput) (*entity.TeamMember, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}

	t, err := uc.teams.GetByID(ctx, tenantID, in.TeamID)
	if err != nil {
		return nil, err
	}

	// Only the captain can add members
	if t.CaptainID != in.CaptainID {
		return nil, entity.ErrForbidden
	}

	// Verify the player exists
	_, err = uc.players.GetByID(ctx, tenantID, in.PlayerID)
	if err != nil {
		return nil, err
	}

	// Check team capacity
	members, err := uc.teams.ListMembers(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	if len(members) >= t.MaxMembers {
		return nil, entity.ErrTeamFull
	}

	role := in.Role
	if role == "" {
		role = "player"
	}

	member := &entity.TeamMember{
		TeamID:   in.TeamID,
		PlayerID: in.PlayerID,
		Role:     role,
		JoinedAt: time.Now().UTC(),
	}

	if err := uc.teams.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return member, nil
}
