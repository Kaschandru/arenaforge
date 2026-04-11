package payment

import (
	"context"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type ListTransactionsInput struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListTransactionsOutput struct {
	Transactions []*entity.Transaction `json:"transactions"`
}

type ListTransactionsUseCase struct {
	txnRepo repository.TransactionRepository
}

func NewListTransactionsUseCase(txnRepo repository.TransactionRepository) *ListTransactionsUseCase {
	return &ListTransactionsUseCase{txnRepo: txnRepo}
}

func (uc *ListTransactionsUseCase) Execute(ctx context.Context, input ListTransactionsInput) (*ListTransactionsOutput, error) {
	tenantID := tenant.FromContext(ctx)

	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}

	txns, err := uc.txnRepo.List(ctx, tenantID, limit, input.Offset)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	return &ListTransactionsOutput{Transactions: txns}, nil
}
