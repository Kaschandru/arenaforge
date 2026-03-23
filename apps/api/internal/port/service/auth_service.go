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
	// GenerateToken issues a short-lived access token for the given claims.
	// For OIDC providers the token comes from the IdP — this returns an error.
	GenerateToken(ctx context.Context, claims Claims) (string, error)

	// GenerateRefreshToken issues a long-lived refresh token for the given claims.
	// The refresh token carries a "token_type:refresh" claim so it cannot be used
	// as an access token.
	GenerateRefreshToken(ctx context.Context, claims Claims) (string, error)

	// ValidateToken verifies an access token and returns decoded claims.
	// Works for both JWT (local HMAC) and OIDC (JWKS endpoint / introspection).
	ValidateToken(ctx context.Context, token string) (*Claims, error)

	// ValidateRefreshToken verifies a refresh token and returns decoded claims.
	// Returns ErrInvalidRefreshToken if the token is not a refresh token.
	ValidateRefreshToken(ctx context.Context, token string) (*Claims, error)

	// Provider returns "jwt" or "oidc".
	Provider() string
}
