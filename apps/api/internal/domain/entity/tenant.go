package entity

import (
	"time"

	"github.com/google/uuid"
)

// PlanTier represents the subscription plan for a tenant.
type PlanTier string

const (
	PlanFree       PlanTier = "free"
	PlanPro        PlanTier = "pro"
	PlanBusiness   PlanTier = "business"
	PlanEnterprise PlanTier = "enterprise"
)

// Branding holds tenant-specific UI customisation.
type Branding struct {
	LogoURL        string `json:"logo_url,omitempty"`
	PrimaryColor   string `json:"primary_color,omitempty"`
	SecondaryColor string `json:"secondary_color,omitempty"`
	FontFamily     string `json:"font_family,omitempty"`
	CustomCSS      string `json:"custom_css,omitempty"`
}

// Tenant represents an isolated workspace (game studio or organiser).
type Tenant struct {
	ID        uuid.UUID      `json:"id"         db:"id"`
	Name      string         `json:"name"       db:"name"`
	Slug      string         `json:"slug"       db:"slug"`
	Domain    string         `json:"domain"     db:"domain"`
	PlanTier  PlanTier       `json:"plan_tier"  db:"plan_tier"`
	Branding  Branding       `json:"branding"   db:"-"` // serialised as JSON column
	Settings  map[string]any `json:"settings"   db:"-"` // serialised as JSON column
	IsActive  bool           `json:"is_active"  db:"is_active"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt time.Time      `json:"updated_at" db:"updated_at"`
}

// TenantAPIKey represents a hashed API key used by the SDK to authenticate.
type TenantAPIKey struct {
	ID        uuid.UUID  `json:"id"         db:"id"`
	TenantID  uuid.UUID  `json:"tenant_id"  db:"tenant_id"`
	Name      string     `json:"name"       db:"name"`
	KeyPrefix string     `json:"key_prefix" db:"key_prefix"` // first 8 chars, safe to display
	KeyHash   string     `json:"-"          db:"key_hash"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	RevokedAt *time.Time `json:"revoked_at" db:"revoked_at"`
}
