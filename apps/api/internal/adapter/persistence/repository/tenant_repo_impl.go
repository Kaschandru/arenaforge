package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

// tenantRow scans tenant columns — Branding and Settings are stored as JSON text.
// Nullable columns (added via ALTER TABLE migration) use sql.Null* types.
type tenantRow struct {
	ID        string         `db:"id"`
	Name      string         `db:"name"`
	Slug      string         `db:"slug"`
	Domain    sql.NullString `db:"domain"`
	PlanTier  sql.NullString `db:"plan_tier"`
	Branding  sql.NullString `db:"branding"`
	Settings  sql.NullString `db:"settings"`
	IsActive  sql.NullBool   `db:"is_active"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
}

func (r *tenantRow) toEntity() (*entity.Tenant, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	var branding entity.Branding
	if r.Branding.Valid && r.Branding.String != "" && r.Branding.String != "null" {
		_ = json.Unmarshal([]byte(r.Branding.String), &branding)
	}
	settings := map[string]any{}
	if r.Settings.Valid && r.Settings.String != "" && r.Settings.String != "null" {
		_ = json.Unmarshal([]byte(r.Settings.String), &settings)
	}
	return &entity.Tenant{
		ID:        id,
		Name:      r.Name,
		Slug:      r.Slug,
		Domain:    r.Domain.String,
		PlanTier:  entity.PlanTier(r.PlanTier.String),
		Branding:  branding,
		Settings:  settings,
		IsActive:  r.IsActive.Bool,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}, nil
}

// apiKeyRow scans tenant_api_keys rows.
type apiKeyRow struct {
	ID        string       `db:"id"`
	TenantID  string       `db:"tenant_id"`
	Name      string       `db:"name"`
	KeyPrefix string       `db:"key_prefix"`
	KeyHash   string       `db:"key_hash"`
	CreatedAt time.Time    `db:"created_at"`
	RevokedAt sql.NullTime `db:"revoked_at"`
}

func (r *apiKeyRow) toEntity() (*entity.TenantAPIKey, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(r.TenantID)
	if err != nil {
		return nil, err
	}
	k := &entity.TenantAPIKey{
		ID:        id,
		TenantID:  tenantID,
		Name:      r.Name,
		KeyPrefix: r.KeyPrefix,
		KeyHash:   r.KeyHash,
		CreatedAt: r.CreatedAt,
	}
	if r.RevokedAt.Valid {
		k.RevokedAt = &r.RevokedAt.Time
	}
	return k, nil
}

type tenantRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewTenantRepository(db *sqlx.DB, d dialect.Dialect) *tenantRepoImpl {
	return &tenantRepoImpl{db: db, dialect: d}
}

func (r *tenantRepoImpl) Create(ctx context.Context, t *entity.Tenant) error {
	brandingJSON, _ := json.Marshal(t.Branding)
	settingsJSON, _ := json.Marshal(t.Settings)
	_, err := r.db.ExecContext(ctx, r.dialect.InsertTenant(),
		t.ID.String(), t.Name, t.Slug, t.Domain, string(t.PlanTier),
		string(brandingJSON), string(settingsJSON), t.IsActive,
		t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *tenantRepoImpl) GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error) {
	var row tenantRow
	if err := r.db.GetContext(ctx, &row, r.dialect.SelectTenantByID(), id.String()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrTenantNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *tenantRepoImpl) GetBySlug(ctx context.Context, slug string) (*entity.Tenant, error) {
	var row tenantRow
	if err := r.db.GetContext(ctx, &row, r.dialect.SelectTenantBySlug(), slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrTenantNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *tenantRepoImpl) Update(ctx context.Context, t *entity.Tenant) error {
	_, err := r.db.ExecContext(ctx, r.dialect.UpdateTenant(),
		t.Name, t.Slug, t.Domain, t.UpdatedAt, t.ID.String(),
	)
	return err
}

func (r *tenantRepoImpl) UpdateBranding(ctx context.Context, id uuid.UUID, branding entity.Branding) error {
	brandingJSON, err := json.Marshal(branding)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, r.dialect.UpdateTenantBranding(),
		string(brandingJSON), time.Now().UTC(), id.String(),
	)
	return err
}

func (r *tenantRepoImpl) CreateAPIKey(ctx context.Context, key *entity.TenantAPIKey) error {
	_, err := r.db.ExecContext(ctx, r.dialect.InsertTenantAPIKey(),
		key.ID.String(), key.TenantID.String(), key.Name,
		key.KeyPrefix, key.KeyHash, key.CreatedAt,
	)
	return err
}

func (r *tenantRepoImpl) ListAPIKeys(ctx context.Context, tenantID uuid.UUID) ([]*entity.TenantAPIKey, error) {
	var rows []apiKeyRow
	if err := r.db.SelectContext(ctx, &rows, r.dialect.SelectTenantAPIKeys(), tenantID.String()); err != nil {
		return nil, err
	}
	keys := make([]*entity.TenantAPIKey, 0, len(rows))
	for i := range rows {
		k, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (r *tenantRepoImpl) RevokeAPIKey(ctx context.Context, tenantID, keyID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, r.dialect.RevokeTenantAPIKey(),
		time.Now().UTC(), keyID.String(), tenantID.String(),
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return entity.ErrAPIKeyNotFound
	}
	return nil
}
