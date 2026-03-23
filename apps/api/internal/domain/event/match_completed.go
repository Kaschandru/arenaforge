package event

import (
	"time"

	"github.com/google/uuid"
)

const MatchCompleted = "match.completed"

type MatchCompletedEvent struct {
	MatchID      uuid.UUID `json:"match_id"`
	TournamentID uuid.UUID `json:"tournament_id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	WinnerID     uuid.UUID `json:"winner_id"`
	OccurredAt   time.Time `json:"occurred_at"`
}
