package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type TenantRepository interface {
	Create(ctx context.Context, tenant *entity.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Tenant, error)
	Update(ctx context.Context, tenant *entity.Tenant) error
	UpdateBranding(ctx context.Context, id uuid.UUID, branding entity.Branding) error

	// API key management
	CreateAPIKey(ctx context.Context, key *entity.TenantAPIKey) error
	ListAPIKeys(ctx context.Context, tenantID uuid.UUID) ([]*entity.TenantAPIKey, error)
	RevokeAPIKey(ctx context.Context, tenantID, keyID uuid.UUID) error
}
