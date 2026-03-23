package entity

import (
	"time"

	"github.com/google/uuid"
)

type JamStatus string

const (
	JamStatusOpen      JamStatus = "open"
	JamStatusVoting    JamStatus = "voting"
	JamStatusCompleted JamStatus = "completed"
)

type Jam struct {
	ID          uuid.UUID `json:"id" db:"id"`
	TenantID    uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Theme       string    `json:"theme" db:"theme"`
	Status      JamStatus `json:"status" db:"status"`
	StartAt     time.Time `json:"start_at" db:"start_at"`
	EndAt       time.Time `json:"end_at" db:"end_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
