package event

import (
	"time"

	"github.com/google/uuid"
)

const TournamentCreated = "tournament.created"

type TournamentCreatedEvent struct {
	TournamentID uuid.UUID `json:"tournament_id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	GameID       uuid.UUID `json:"game_id"`
	Name         string    `json:"name"`
	OccurredAt   time.Time `json:"occurred_at"`
}
