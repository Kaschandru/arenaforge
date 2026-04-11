package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CreateEntryFeeInput struct {
	TournamentID uuid.UUID `json:"tournament_id"`
	PlayerID     uuid.UUID `json:"player_id"`
	Amount       int64     `json:"amount"`
	Currency     string    `json:"currency"`
}

type CreateEntryFeeOutput struct {
	Transaction *entity.Transaction `json:"transaction"`
	OrderID     string              `json:"order_id"`
}

type CreateEntryFeeUseCase struct {
	txnRepo        repository.TransactionRepository
	tournamentRepo repository.TournamentRepository
	paymentSvc     portservice.PaymentService
}

func NewCreateEntryFeeUseCase(
	txnRepo repository.TransactionRepository,
	tournamentRepo repository.TournamentRepository,
	paymentSvc portservice.PaymentService,
) *CreateEntryFeeUseCase {
	return &CreateEntryFeeUseCase{
		txnRepo:        txnRepo,
		tournamentRepo: tournamentRepo,
		paymentSvc:     paymentSvc,
	}
}

func (uc *CreateEntryFeeUseCase) Execute(ctx context.Context, input CreateEntryFeeInput) (*CreateEntryFeeOutput, error) {
	tenantID := tenant.FromContext(ctx)

	// Verify tournament exists
	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.TournamentID)
	if err != nil {
		return nil, fmt.Errorf("get tournament: %w", err)
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	currency := input.Currency
	if currency == "" {
		currency = "INR"
	}

	// Create payment order via gateway
	metadata := map[string]string{
		"tenant_id":     tenantID.String(),
		"tournament_id": input.TournamentID.String(),
		"player_id":     input.PlayerID.String(),
	}
	orderID, err := uc.paymentSvc.CreateOrder(ctx, input.Amount, currency, metadata)
	if err != nil {
		return nil, fmt.Errorf("create payment order: %w", err)
	}

	now := time.Now()
	txn := &entity.Transaction{
		ID:             uuid.New(),
		TenantID:       tenantID,
		Type:           entity.TxnEntryFee,
		Amount:         input.Amount,
		Currency:       currency,
		Status:         entity.TxnPending,
		Gateway:        "stub",
		GatewayRef:     orderID,
		GatewayPayload: map[string]any{"order_id": orderID},
		PlayerID:       &input.PlayerID,
		TournamentID:   &input.TournamentID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := uc.txnRepo.Create(ctx, txn); err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	return &CreateEntryFeeOutput{
		Transaction: txn,
		OrderID:     orderID,
	}, nil
}
