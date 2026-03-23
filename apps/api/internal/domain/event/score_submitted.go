package event

import (
	"time"

	"github.com/google/uuid"
)

const ScoreSubmitted = "score.submitted"

type ScoreSubmittedEvent struct {
	MatchID    uuid.UUID `json:"match_id"`
	PlayerID   uuid.UUID `json:"player_id"`
	TenantID   uuid.UUID `json:"tenant_id"`
	Score      int64     `json:"score"`
	OccurredAt time.Time `json:"occurred_at"`
}
