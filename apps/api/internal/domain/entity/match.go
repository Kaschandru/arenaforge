package entity

import (
	"time"

	"github.com/google/uuid"
)

type MatchStatus string

const (
	MatchStatusPending   MatchStatus = "pending"
	MatchStatusOngoing   MatchStatus = "ongoing"
	MatchStatusCompleted MatchStatus = "completed"
)

type Match struct {
	ID           uuid.UUID   `json:"id" db:"id"`
	TenantID     uuid.UUID   `json:"tenant_id" db:"tenant_id"`
	TournamentID uuid.UUID   `json:"tournament_id" db:"tournament_id"`
	Round        int         `json:"round" db:"round"`
	Player1ID    uuid.UUID   `json:"player1_id" db:"player1_id"`
	Player2ID    uuid.UUID   `json:"player2_id" db:"player2_id"`
	WinnerID     *uuid.UUID  `json:"winner_id,omitempty" db:"winner_id"`
	Score1       int         `json:"score1" db:"score1"`
	Score2       int         `json:"score2" db:"score2"`
	Status       MatchStatus `json:"status" db:"status"`
	CreatedAt    time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at" db:"updated_at"`
}
