package entity

import (
	"time"

	"github.com/google/uuid"
)

type LeaderboardEntry struct {
	ID        uuid.UUID `json:"id" db:"id"`
	TenantID  uuid.UUID `json:"tenant_id" db:"tenant_id"`
	GameID    uuid.UUID `json:"game_id" db:"game_id"`
	PlayerID  uuid.UUID `json:"player_id" db:"player_id"`
	Score     int64     `json:"score" db:"score"`
	Rank      int       `json:"rank" db:"rank"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
