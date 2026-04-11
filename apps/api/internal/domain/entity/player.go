package entity

import (
	"time"

	"github.com/google/uuid"
)

type Player struct {
	ID           uuid.UUID      `json:"id" db:"id"`
	TenantID     uuid.UUID      `json:"tenant_id" db:"tenant_id"`
	Email        string         `json:"email" db:"email"`
	Username     string         `json:"username" db:"username"`
	PasswordHash string         `json:"-" db:"password_hash"`
	Roles        []string       `json:"roles" db:"roles"`
	AvatarURL    string         `json:"avatar_url" db:"avatar_url"`
	DisplayName  string         `json:"display_name" db:"display_name"`
	Bio          string         `json:"bio" db:"bio"`
	Stats        map[string]any `json:"stats" db:"-"`
	EloRatings   map[string]any `json:"elo_ratings" db:"-"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`
}
