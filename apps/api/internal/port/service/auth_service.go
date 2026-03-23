package service

import (
	"context"

	"github.com/google/uuid"
)

// AuthProvider constants — used in config and adapter selection.
const (
	AuthProviderJWT  = "jwt"  // Forms login (username + password) — default for dev
	AuthProviderOIDC = "oidc" // SSO via OpenID Connect (Okta, Azure AD, Google Workspace)
)

// Claims represents decoded, validated authentication claims.
// Populated from a JWT or OIDC access token; stored in fiber.Locals("claims").
type Claims struct {
	PlayerID uuid.UUID `json:"player_id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Email    string    `json:"email"`
	Roles    []string  `json:"roles"`
	// Provider records which backend issued the token ("jwt" or "oidc")
	Provider string `json:"provider"`
}

// HasRole returns true when the claims include the specified role.
func (c *Claims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// AuthService is the port implemented by JWTAuthService and OIDCAuthService.
// The concrete adapter is chosen in infra/di/container.go — no use case code changes.
type AuthService interface {
	// GenerateToken issues a signed token for the given claims (JWT provider).
	// For OIDC providers the token comes from the IdP — this returns an error.
	GenerateToken(ctx context.Context, claims Claims) (string, error)

	// ValidateToken verifies a token and returns decoded claims.
	// Works for both JWT (local HMAC) and OIDC (JWKS endpoint / introspection).
	ValidateToken(ctx context.Context, token string) (*Claims, error)

	// Provider returns "jwt" or "oidc".
	Provider() string
}
