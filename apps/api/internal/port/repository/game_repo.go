package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/google/uuid"
)

type GameRepository interface {
	Create(ctx context.Context, game *entity.Game) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Game, error)
	List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Game], error)
	Update(ctx context.Context, game *entity.Game) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}
