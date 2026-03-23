package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/google/uuid"
)

type JamRepository interface {
	Create(ctx context.Context, jam *entity.Jam) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Jam, error)
	List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Jam], error)
	Update(ctx context.Context, jam *entity.Jam) error
}
