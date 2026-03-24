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
	GetBySlug(ctx context.Context, tenantID uuid.UUID, slug string) (*entity.Game, error)
	List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Game], error)
	Update(ctx context.Context, game *entity.Game) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	SetActiveBuild(ctx context.Context, tenantID, gameID, buildID uuid.UUID) error

	// Build methods
	CreateBuild(ctx context.Context, build *entity.GameBuild) error
	GetBuild(ctx context.Context, gameID, buildID uuid.UUID) (*entity.GameBuild, error)
	ListBuilds(ctx context.Context, gameID uuid.UUID) ([]*entity.GameBuild, error)
	UpdateBuildStatus(ctx context.Context, buildID uuid.UUID, status entity.BuildStatus) error
}