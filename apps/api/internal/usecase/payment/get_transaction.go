package payment

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type GetTransactionUseCase struct {
	txnRepo repository.TransactionRepository
}

func NewGetTransactionUseCase(txnRepo repository.TransactionRepository) *GetTransactionUseCase {
	return &GetTransactionUseCase{txnRepo: txnRepo}
}

func (uc *GetTransactionUseCase) Execute(ctx context.Context, id uuid.UUID) (*entity.Transaction, error) {
	tenantID := tenant.FromContext(ctx)

	txn, err := uc.txnRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if txn == nil {
		return nil, entity.ErrTransactionNotFound
	}

	return txn, nil
}
