package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
)

// OIDCConfig holds the settings needed to validate tokens from an OIDC IdP.
// Populated from config.Auth when AF_AUTH_PROVIDER=oidc.
type OIDCConfig struct {
	// IssuerURL is the base URL of the IdP (e.g. https://accounts.google.com)
	IssuerURL string
	// ClientID must match the "aud" claim in access tokens
	ClientID string
	// JWKSURL is the endpoint serving the IdP's public keys.
	// Auto-discovered from IssuerURL/.well-known/openid-configuration if empty.
	JWKSURL string
	// ClaimPlayerID is the JWT claim that maps to the ArenaForge player ID.
	// Defaults to "sub".
	ClaimPlayerID string
	// ClaimEmail defaults to "email".
	ClaimEmail string
	// ClaimRoles defaults to "roles".
	ClaimRoles string
}

// OIDCAuthService validates OIDC access tokens using the IdP's JWKS endpoint.
// It caches the JWKS response and refreshes it on key-not-found.
type OIDCAuthService struct {
	cfg    OIDCConfig
	mu     sync.RWMutex
	keySet map[string]any // kid → *rsa.PublicKey | *ecdsa.PublicKey
}

func NewOIDCAuthService(cfg OIDCConfig) (*OIDCAuthService, error) {
	s := &OIDCAuthService{cfg: cfg, keySet: make(map[string]any)}

	if cfg.ClaimPlayerID == "" {
		s.cfg.ClaimPlayerID = "sub"
	}
	if cfg.ClaimEmail == "" {
		s.cfg.ClaimEmail = "email"
	}
	if cfg.ClaimRoles == "" {
		s.cfg.ClaimRoles = "roles"
	}

	// Auto-discover JWKS URL if not provided
	if s.cfg.JWKSURL == "" {
		url, err := discoverJWKSURL(cfg.IssuerURL)
		if err != nil {
			return nil, fmt.Errorf("oidc: failed to discover JWKS URL: %w", err)
		}
		s.cfg.JWKSURL = url
	}

	// Pre-fetch keys
	if err := s.refreshKeys(context.Background()); err != nil {
		return nil, fmt.Errorf("oidc: failed to fetch JWKS: %w", err)
	}
	return s, nil
}

func (s *OIDCAuthService) Provider() string { return portservice.AuthProviderOIDC }

// GenerateToken is not supported for OIDC — tokens come from the IdP.
func (s *OIDCAuthService) GenerateToken(_ context.Context, _ portservice.Claims) (string, error) {
	return "", fmt.Errorf("token generation is not supported for OIDC provider — use the IdP login flow")
}

// GenerateRefreshToken is not supported for OIDC — refresh is handled by the IdP.
func (s *OIDCAuthService) GenerateRefreshToken(_ context.Context, _ portservice.Claims) (string, error) {
	return "", fmt.Errorf("refresh token generation is not supported for OIDC provider")
}

// ValidateRefreshToken is not supported for OIDC — refresh is handled by the IdP.
func (s *OIDCAuthService) ValidateRefreshToken(_ context.Context, _ string) (*portservice.Claims, error) {
	return nil, fmt.Errorf("refresh token validation is not supported for OIDC provider")
}

func (s *OIDCAuthService) ValidateToken(ctx context.Context, tokenStr string) (*portservice.Claims, error) {
	// Parse without verifying first to get the key ID (kid)
	unverified, _, err := jwt.NewParser().ParseUnverified(tokenStr, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("oidc: malformed token")
	}
	kid, _ := unverified.Header["kid"].(string)

	key, err := s.getKey(ctx, kid)
	if err != nil {
		return nil, err
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return key, nil
	}, jwt.WithIssuedAt(), jwt.WithExpirationRequired())
	if err != nil {
		return nil, fmt.Errorf("oidc: token validation failed: %w", err)
	}

	mc, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("oidc: invalid claims")
	}

	// Validate audience
	if s.cfg.ClientID != "" {
		aud, _ := mc["aud"]
		switch v := aud.(type) {
		case string:
			if v != s.cfg.ClientID {
				return nil, fmt.Errorf("oidc: audience mismatch")
			}
		case []interface{}:
			found := false
			for _, a := range v {
				if a == s.cfg.ClientID {
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("oidc: audience mismatch")
			}
		default:
			return nil, fmt.Errorf("oidc: missing audience claim")
		}
	}

	return s.mapClaims(mc), nil
}

func (s *OIDCAuthService) mapClaims(mc jwt.MapClaims) *portservice.Claims {
	c := &portservice.Claims{Provider: portservice.AuthProviderOIDC}
	c.Email, _ = mc[s.cfg.ClaimEmail].(string)

	if sub, _ := mc[s.cfg.ClaimPlayerID].(string); sub != "" {
		c.PlayerID, _ = uuid.Parse(sub)
	}
	if tid, _ := mc["tenant_id"].(string); tid != "" {
		c.TenantID, _ = uuid.Parse(tid)
	}
	if roles, ok := mc[s.cfg.ClaimRoles].([]any); ok {
		for _, r := range roles {
			if rs, ok := r.(string); ok {
				c.Roles = append(c.Roles, rs)
			}
		}
	}
	return c
}

func (s *OIDCAuthService) getKey(ctx context.Context, kid string) (any, error) {
	s.mu.RLock()
	key, found := s.keySet[kid]
	s.mu.RUnlock()
	if found {
		return key, nil
	}
	// Refresh and retry once
	if err := s.refreshKeys(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	key, found = s.keySet[kid]
	s.mu.RUnlock()
	if !found {
		return nil, fmt.Errorf("oidc: unknown key id %q", kid)
	}
	return key, nil
}

// refreshKeys fetches the JWKS and populates the in-memory key set.
// This is a simplified JWKS fetch; production use should leverage a proper
// OIDC library (e.g. coreos/go-oidc) for full algorithm support.
func (s *OIDCAuthService) refreshKeys(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.JWKSURL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("oidc: JWKS fetch failed: %w", err)
	}
	defer resp.Body.Close()

	var jwks struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return fmt.Errorf("oidc: JWKS decode failed: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// NOTE: full key parsing (RSA, EC) should use a dedicated JWKS library.
	// This stub stores raw JSON for illustration; swap in coreos/go-oidc for production.
	for _, raw := range jwks.Keys {
		var header struct {
			Kid string `json:"kid"`
		}
		if err := json.Unmarshal(raw, &header); err == nil && header.Kid != "" {
			s.keySet[header.Kid] = raw // placeholder — replace with parsed key
		}
	}
	return nil
}

func discoverJWKSURL(issuerURL string) (string, error) {
	discoveryURL := strings.TrimRight(issuerURL, "/") + "/.well-known/openid-configuration"
	resp, err := http.Get(discoveryURL) //nolint:noctx
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var doc struct {
		JWKSURI string `json:"jwks_uri"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return "", err
	}
	if doc.JWKSURI == "" {
		return "", fmt.Errorf("jwks_uri not found in OpenID configuration")
	}
	return doc.JWKSURI, nil
}
