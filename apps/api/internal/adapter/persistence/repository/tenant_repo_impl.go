package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

type tenantRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewTenantRepository(db *sqlx.DB, d dialect.Dialect) *tenantRepoImpl {
	return &tenantRepoImpl{db: db, dialect: d}
}

func (r *tenantRepoImpl) Create(ctx context.Context, t *entity.Tenant) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO tenants (id, name, slug, logo_url, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		t.ID, t.Name, t.Slug, t.LogoURL, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *tenantRepoImpl) GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error) {
	var t entity.Tenant
	err := r.db.GetContext(ctx, &t, `SELECT * FROM tenants WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepoImpl) GetBySlug(ctx context.Context, slug string) (*entity.Tenant, error) {
	var t entity.Tenant
	err := r.db.GetContext(ctx, &t, `SELECT * FROM tenants WHERE slug = $1`, slug)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepoImpl) Update(ctx context.Context, t *entity.Tenant) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tenants SET name=$2, slug=$3, logo_url=$4, updated_at=$5 WHERE id=$1`,
		t.ID, t.Name, t.Slug, t.LogoURL, t.UpdatedAt,
	)
	return err
}
