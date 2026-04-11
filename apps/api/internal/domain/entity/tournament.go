package entity

import (
	"errors"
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
	ID            uuid.UUID        `json:"id" db:"id"`
	TenantID      uuid.UUID        `json:"tenant_id" db:"tenant_id"`
	GameID        uuid.UUID        `json:"game_id" db:"game_id"`
	Name          string           `json:"name" db:"name"`
	Description   string           `json:"description" db:"description"`
	Status        TournamentStatus `json:"status" db:"status"`
	BracketType   BracketType      `json:"bracket_type" db:"bracket_type"`
	MaxPlayers    int              `json:"max_players" db:"max_players"`
	EntryFee      int64            `json:"entry_fee" db:"entry_fee"`
	PrizePool     int64            `json:"prize_pool" db:"prize_pool"`
	StartAt       time.Time        `json:"start_at" db:"start_at"`
	EndAt         *time.Time       `json:"end_at,omitempty" db:"end_at"`
	Slug          string           `json:"slug" db:"slug"`
	Seeding       string           `json:"seeding" db:"seeding"`
	Rules         string           `json:"rules" db:"rules"`
	PrizeConfig   map[string]any   `json:"prize_config" db:"-"`
	ScoringConfig map[string]any   `json:"scoring_config" db:"-"`
	CreatedBy     uuid.UUID        `json:"created_by" db:"created_by"`
	CreatedAt     time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at" db:"updated_at"`
}

// TournamentRegistration represents a player's registration for a tournament.
type TournamentRegistration struct {
	ID           uuid.UUID `json:"id" db:"id"`
	TournamentID uuid.UUID `json:"tournament_id" db:"tournament_id"`
	PlayerID     uuid.UUID `json:"player_id" db:"player_id"`
	Status       string    `json:"status" db:"status"`
	Seed         *int      `json:"seed,omitempty" db:"seed"`
	RegisteredAt time.Time `json:"registered_at" db:"registered_at"`
}

func (t *Tournament) CanAcceptRegistration() bool {
	return t.Status == TournamentStatusOpen
}

func (t *Tournament) Publish() error {
	if t.Status != TournamentStatusDraft {
		return errors.New("tournament can only be published from draft status")
	}
	if t.GameID == uuid.Nil {
		return errors.New("tournament must have a game assigned")
	}
	if t.MaxPlayers <= 0 {
		return errors.New("tournament must have max_players > 0")
	}
	t.Status = TournamentStatusOpen
	t.UpdatedAt = time.Now()
	return nil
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

func (t *Tournament) Cancel() error {
	if t.Status == TournamentStatusCompleted {
		return errors.New("cannot cancel a completed tournament")
	}
	if t.Status == TournamentStatusCancelled {
		return errors.New("tournament is already cancelled")
	}
	t.Status = TournamentStatusCancelled
	t.UpdatedAt = time.Now()
	return nil
}
