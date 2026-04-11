package entity

import (
	"time"

	"github.com/google/uuid"
)

type MatchStatus string

const (
	MatchStatusPending    MatchStatus = "pending"
	MatchStatusOngoing    MatchStatus = "ongoing"
	MatchStatusInProgress MatchStatus = "in_progress"
	MatchStatusCompleted  MatchStatus = "completed"
	MatchStatusDisputed   MatchStatus = "disputed"
	MatchStatusBye        MatchStatus = "bye"
)

type Match struct {
	ID           uuid.UUID      `json:"id" db:"id"`
	TenantID     uuid.UUID      `json:"tenant_id" db:"tenant_id"`
	TournamentID uuid.UUID      `json:"tournament_id" db:"tournament_id"`
	Round        int            `json:"round" db:"round"`
	Position     int            `json:"position" db:"position"`
	BracketSide  string         `json:"bracket_side" db:"bracket_side"`
	Player1ID    *uuid.UUID     `json:"player1_id,omitempty" db:"player1_id"`
	Player2ID    *uuid.UUID     `json:"player2_id,omitempty" db:"player2_id"`
	WinnerID     *uuid.UUID     `json:"winner_id,omitempty" db:"winner_id"`
	Score1       int            `json:"score1" db:"score1"`
	Score2       int            `json:"score2" db:"score2"`
	Status       MatchStatus    `json:"status" db:"status"`
	NextMatchID  *uuid.UUID     `json:"next_match_id,omitempty" db:"next_match_id"`
	ScheduledAt  *time.Time     `json:"scheduled_at,omitempty" db:"scheduled_at"`
	StartedAt    *time.Time     `json:"started_at,omitempty" db:"started_at"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty" db:"completed_at"`
	Metadata     map[string]any `json:"metadata" db:"-"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`
}
