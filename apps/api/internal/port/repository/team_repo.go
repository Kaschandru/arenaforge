package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type TeamRepository interface {
	Create(ctx context.Context, team *entity.Team) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Team, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Team, error)
	Update(ctx context.Context, team *entity.Team) error
	AddMember(ctx context.Context, member *entity.TeamMember) error
	RemoveMember(ctx context.Context, teamID, playerID uuid.UUID) error
	ListMembers(ctx context.Context, teamID uuid.UUID) ([]*entity.TeamMember, error)
}
