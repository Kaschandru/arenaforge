package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

// transactionDialect extends dialect.Dialect with transaction-specific query methods.
type transactionDialect interface {
	dialect.Dialect
	InsertTransaction() string
	SelectTransactionByID() string
	SelectTransactionsByTenant() string
	SelectTransactionByGatewayRef() string
	UpdateTransactionStatus() string
}

type transactionRepoImpl struct {
	db      *sqlx.DB
	dialect transactionDialect
}

func NewTransactionRepository(db *sqlx.DB, d transactionDialect) *transactionRepoImpl {
	return &transactionRepoImpl{db: db, dialect: d}
}

// transactionRow is an internal scanning struct that handles gateway_payload as a raw string.
type transactionRow struct {
	ID             uuid.UUID                `db:"id"`
	TenantID       uuid.UUID                `db:"tenant_id"`
	Type           entity.TransactionType   `db:"type"`
	Amount         int64                    `db:"amount"`
	Currency       string                   `db:"currency"`
	Status         entity.TransactionStatus `db:"status"`
	Gateway        sql.NullString           `db:"gateway"`
	GatewayRef     sql.NullString           `db:"gateway_ref"`
	GatewayPayload string                   `db:"gateway_payload"`
	PlayerID       *uuid.UUID               `db:"player_id"`
	TournamentID   *uuid.UUID               `db:"tournament_id"`
	CreatedAt      time.Time                `db:"created_at"`
	UpdatedAt      time.Time                `db:"updated_at"`
}

func (row *transactionRow) toEntity() *entity.Transaction {
	txn := &entity.Transaction{
		ID:           row.ID,
		TenantID:     row.TenantID,
		Type:         row.Type,
		Amount:       row.Amount,
		Currency:     row.Currency,
		Status:       row.Status,
		Gateway:      row.Gateway.String,
		GatewayRef:   row.GatewayRef.String,
		PlayerID:     row.PlayerID,
		TournamentID: row.TournamentID,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
	if row.GatewayPayload != "" {
		_ = json.Unmarshal([]byte(row.GatewayPayload), &txn.GatewayPayload)
	}
	if txn.GatewayPayload == nil {
		txn.GatewayPayload = make(map[string]any)
	}
	return txn
}

func (r *transactionRepoImpl) Create(ctx context.Context, txn *entity.Transaction) error {
	payload, err := json.Marshal(txn.GatewayPayload)
	if err != nil {
		payload = []byte("{}")
	}
	query := r.dialect.InsertTransaction()
	_, err = r.db.ExecContext(ctx, query,
		txn.ID, txn.TenantID, txn.Type, txn.Amount, txn.Currency,
		txn.Status, txn.Gateway, txn.GatewayRef, string(payload),
		txn.PlayerID, txn.TournamentID, txn.CreatedAt, txn.UpdatedAt,
	)
	return err
}

func (r *transactionRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Transaction, error) {
	query := r.dialect.SelectTransactionByID()
	var row transactionRow
	err := r.db.GetContext(ctx, &row, query, tenantID, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return row.toEntity(), nil
}

func (r *transactionRepoImpl) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Transaction, error) {
	query := r.dialect.SelectTransactionsByTenant()
	var rows []transactionRow
	if err := r.db.SelectContext(ctx, &rows, query, tenantID, limit, offset); err != nil {
		return nil, err
	}
	txns := make([]*entity.Transaction, len(rows))
	for i, row := range rows {
		txns[i] = row.toEntity()
	}
	return txns, nil
}

func (r *transactionRepoImpl) GetByGatewayRef(ctx context.Context, gatewayRef string) (*entity.Transaction, error) {
	query := r.dialect.SelectTransactionByGatewayRef()
	var row transactionRow
	err := r.db.GetContext(ctx, &row, query, gatewayRef)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return row.toEntity(), nil
}

func (r *transactionRepoImpl) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.TransactionStatus) error {
	query := r.dialect.UpdateTransactionStatus()
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}
