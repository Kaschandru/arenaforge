package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type gameRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewGameRepository(db *sqlx.DB, d dialect.Dialect) *gameRepoImpl {
	return &gameRepoImpl{db: db, dialect: d}
}

func (r *gameRepoImpl) Create(ctx context.Context, g *entity.Game) error {
	query := r.dialect.InsertGame()
	_, err := r.db.ExecContext(ctx, query,
		g.ID, g.TenantID, g.Name, g.Description, g.Genre,
		g.BuildURL, g.ThumbnailURL, g.CreatedAt, g.UpdatedAt,
	)
	return err
}

func (r *gameRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Game, error) {
	query := r.dialect.SelectGameByID()
	var g entity.Game
	err := r.db.GetContext(ctx, &g, query, tenantID, id)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *gameRepoImpl) List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Game], error) {
	var games []entity.Game
	err := r.db.SelectContext(ctx, &games,
		`SELECT * FROM games WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, page.Limit, page.Offset,
	)
	if err != nil {
		return nil, err
	}
	return &pagination.Result[entity.Game]{Items: games}, nil
}

func (r *gameRepoImpl) Update(ctx context.Context, g *entity.Game) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE games SET name=$3, description=$4, genre=$5, build_url=$6, thumbnail_url=$7, updated_at=$8 WHERE tenant_id=$1 AND id=$2`,
		g.TenantID, g.ID, g.Name, g.Description, g.Genre, g.BuildURL, g.ThumbnailURL, g.UpdatedAt,
	)
	return err
}

func (r *gameRepoImpl) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM games WHERE tenant_id = $1 AND id = $2`,
		tenantID, id,
	)
	return err
}
