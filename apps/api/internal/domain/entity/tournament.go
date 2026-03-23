package entity

import (
	"time"

	"github.com/google/uuid"
)

type TournamentStatus string

const (
	TournamentStatusDraft      TournamentStatus = "draft"
	TournamentStatusOpen       TournamentStatus = "open"
	TournamentStatusInProgress TournamentStatus = "in_progress"
	TournamentStatusCompleted  TournamentStatus = "completed"
	TournamentStatusCancelled  TournamentStatus = "cancelled"
)

type BracketType string

const (
	BracketSingleElim BracketType = "single_elimination"
	BracketDoubleElim BracketType = "double_elimination"
	BracketRoundRobin BracketType = "round_robin"
	BracketSwiss      BracketType = "swiss"
)

type Tournament struct {
	ID          uuid.UUID        `json:"id" db:"id"`
	TenantID    uuid.UUID        `json:"tenant_id" db:"tenant_id"`
	GameID      uuid.UUID        `json:"game_id" db:"game_id"`
	Name        string           `json:"name" db:"name"`
	Description string           `json:"description" db:"description"`
	Status      TournamentStatus `json:"status" db:"status"`
	BracketType BracketType      `json:"bracket_type" db:"bracket_type"`
	MaxPlayers  int              `json:"max_players" db:"max_players"`
	EntryFee    int64            `json:"entry_fee" db:"entry_fee"`
	PrizePool   int64            `json:"prize_pool" db:"prize_pool"`
	StartAt     time.Time        `json:"start_at" db:"start_at"`
	EndAt       *time.Time       `json:"end_at,omitempty" db:"end_at"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at" db:"updated_at"`
}

func (t *Tournament) CanAcceptRegistration() bool {
	return t.Status == TournamentStatusOpen
}

func (t *Tournament) Start() error {
	if t.Status != TournamentStatusOpen {
		return ErrTournamentNotOpen
	}
	t.Status = TournamentStatusInProgress
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Tournament) Complete() error {
	if t.Status != TournamentStatusInProgress {
		return ErrTournamentNotInProgress
	}
	t.Status = TournamentStatusCompleted
	now := time.Now()
	t.EndAt = &now
	t.UpdatedAt = now
	return nil
}
