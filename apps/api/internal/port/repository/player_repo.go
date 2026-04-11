package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type PlayerRepository interface {
	Create(ctx context.Context, player *entity.Player) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Player, error)
	GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*entity.Player, error)
	Update(ctx context.Context, player *entity.Player) error
	UpdateRoles(ctx context.Context, tenantID, id uuid.UUID, roles []string) error
	ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Player, error)
	UpdateProfile(ctx context.Context, tenantID, id uuid.UUID, displayName, bio, avatarURL string) error
}
