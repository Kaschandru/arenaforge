package entity

import (
	"time"

	"github.com/google/uuid"
)

type Team struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	TenantID   uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name       string     `json:"name" db:"name"`
	Slug       string     `json:"slug" db:"slug"`
	LogoURL    string     `json:"logo_url" db:"logo_url"`
	CaptainID  uuid.UUID  `json:"captain_id" db:"captain_id"`
	GameID     *uuid.UUID `json:"game_id,omitempty" db:"game_id"`
	MaxMembers int        `json:"max_members" db:"max_members"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

type TeamMember struct {
	TeamID   uuid.UUID `json:"team_id" db:"team_id"`
	PlayerID uuid.UUID `json:"player_id" db:"player_id"`
	Role     string    `json:"role" db:"role"`
	JoinedAt time.Time `json:"joined_at" db:"joined_at"`
}
