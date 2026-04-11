package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type TransactionRepository interface {
	Create(ctx context.Context, txn *entity.Transaction) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Transaction, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Transaction, error)
	GetByGatewayRef(ctx context.Context, gatewayRef string) (*entity.Transaction, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.TransactionStatus) error
}
