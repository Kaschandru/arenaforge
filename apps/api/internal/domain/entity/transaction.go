package entity

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TxnEntryFee     TransactionType = "entry_fee"
	TxnSubscription TransactionType = "subscription"
	TxnPayout       TransactionType = "payout"
	TxnRefund       TransactionType = "refund"
)

type TransactionStatus string

const (
	TxnPending   TransactionStatus = "pending"
	TxnCompleted TransactionStatus = "completed"
	TxnFailed    TransactionStatus = "failed"
	TxnRefunded  TransactionStatus = "refunded"
)

type Transaction struct {
	ID             uuid.UUID         `json:"id" db:"id"`
	TenantID       uuid.UUID         `json:"tenant_id" db:"tenant_id"`
	Type           TransactionType   `json:"type" db:"type"`
	Amount         int64             `json:"amount" db:"amount"`
	Currency       string            `json:"currency" db:"currency"`
	Status         TransactionStatus `json:"status" db:"status"`
	Gateway        string            `json:"gateway" db:"gateway"`
	GatewayRef     string            `json:"gateway_ref" db:"gateway_ref"`
	GatewayPayload map[string]any    `json:"gateway_payload" db:"-"`
	PlayerID       *uuid.UUID        `json:"player_id,omitempty" db:"player_id"`
	TournamentID   *uuid.UUID        `json:"tournament_id,omitempty" db:"tournament_id"`
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
}
