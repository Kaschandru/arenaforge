package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
)

var ErrInvalidWebhookSignature = errors.New("invalid webhook signature")
var ErrWebhookPayloadInvalid = errors.New("invalid webhook payload")

type HandleWebhookInput struct {
	Payload   []byte `json:"payload"`
	Signature string `json:"signature"`
}

type HandleWebhookOutput struct {
	Transaction *entity.Transaction `json:"transaction"`
}

type HandleWebhookUseCase struct {
	txnRepo    repository.TransactionRepository
	paymentSvc portservice.PaymentService
	eventBus   portservice.EventBus
}

func NewHandleWebhookUseCase(
	txnRepo repository.TransactionRepository,
	paymentSvc portservice.PaymentService,
	eventBus portservice.EventBus,
) *HandleWebhookUseCase {
	return &HandleWebhookUseCase{
		txnRepo:    txnRepo,
		paymentSvc: paymentSvc,
		eventBus:   eventBus,
	}
}

func (uc *HandleWebhookUseCase) Execute(ctx context.Context, input HandleWebhookInput) (*HandleWebhookOutput, error) {
	// Verify webhook signature
	valid, err := uc.paymentSvc.VerifyWebhook(ctx, input.Payload, input.Signature)
	if err != nil {
		return nil, fmt.Errorf("verify webhook: %w", err)
	}
	if !valid {
		return nil, ErrInvalidWebhookSignature
	}

	// Parse webhook payload to extract gateway reference and status
	var webhookData struct {
		OrderID string `json:"order_id"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(input.Payload, &webhookData); err != nil {
		return nil, ErrWebhookPayloadInvalid
	}

	if webhookData.OrderID == "" {
		return nil, ErrWebhookPayloadInvalid
	}

	// Look up transaction by gateway reference
	txn, err := uc.txnRepo.GetByGatewayRef(ctx, webhookData.OrderID)
	if err != nil {
		return nil, fmt.Errorf("get transaction by gateway ref: %w", err)
	}
	if txn == nil {
		return nil, entity.ErrTransactionNotFound
	}

	// Map webhook status to transaction status
	var newStatus entity.TransactionStatus
	switch webhookData.Status {
	case "paid", "completed", "success":
		newStatus = entity.TxnCompleted
	case "failed", "cancelled":
		newStatus = entity.TxnFailed
	case "refunded":
		newStatus = entity.TxnRefunded
	default:
		// Unknown status, keep pending
		return &HandleWebhookOutput{Transaction: txn}, nil
	}

	if err := uc.txnRepo.UpdateStatus(ctx, txn.ID, newStatus); err != nil {
		return nil, fmt.Errorf("update transaction status: %w", err)
	}
	txn.Status = newStatus

	_ = uc.eventBus.Publish(ctx, "payment."+string(newStatus), txn)

	return &HandleWebhookOutput{Transaction: txn}, nil
}
