package entity

import (
	"time"

	"github.com/google/uuid"
)

type Game struct {
	ID           uuid.UUID `json:"id" db:"id"`
	TenantID     uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description" db:"description"`
	Genre        string    `json:"genre" db:"genre"`
	PlatformTags []string  `json:"platform_tags" db:"platform_tags"`
	BuildURL     string    `json:"build_url" db:"build_url"`
	ThumbnailURL string    `json:"thumbnail_url" db:"thumbnail_url"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
