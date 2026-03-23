// Package auth provides authentication adapter implementations.
// JWTAuthService handles forms-based login (username + password → JWT).
// OIDCAuthService delegates token validation to an external IdP (SSO).
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
)

// jwtClaims is the internal structure embedded in the signed JWT.
type jwtClaims struct {
	jwt.RegisteredClaims
	PlayerID  string   `json:"player_id"`
	TenantID  string   `json:"tenant_id"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	TokenType string   `json:"token_type,omitempty"` // "access" (default) or "refresh"
}

// JWTAuthService implements AuthService using HMAC-SHA256 signed JWTs.
// Used by default in dev and when AF_AUTH_PROVIDER=jwt.
type JWTAuthService struct {
	secret []byte
	expiry time.Duration
}

func NewJWTAuthService(secret string, expiry time.Duration) *JWTAuthService {
	return &JWTAuthService{
		secret: []byte(secret),
		expiry: expiry,
	}
}

func (s *JWTAuthService) Provider() string { return portservice.AuthProviderJWT }

func (s *JWTAuthService) GenerateToken(_ context.Context, claims portservice.Claims) (string, error) {
	now := time.Now()
	jc := jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
			Subject:   claims.PlayerID.String(),
		},
		PlayerID: claims.PlayerID.String(),
		TenantID: claims.TenantID.String(),
		Email:    claims.Email,
		Roles:    claims.Roles,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jc)
	return token.SignedString(s.secret)
}

func (s *JWTAuthService) GenerateRefreshToken(_ context.Context, claims portservice.Claims) (string, error) {
	now := time.Now()
	jc := jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(30 * 24 * time.Hour)), // 30 days
			Subject:   claims.PlayerID.String(),
		},
		PlayerID:  claims.PlayerID.String(),
		TenantID:  claims.TenantID.String(),
		Email:     claims.Email,
		Roles:     claims.Roles,
		TokenType: "refresh",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jc)
	return token.SignedString(s.secret)
}

func (s *JWTAuthService) ValidateToken(_ context.Context, tokenStr string) (*portservice.Claims, error) {
	jc, err := s.parseToken(tokenStr)
	if err != nil {
		return nil, err
	}
	if jc.TokenType == "refresh" {
		return nil, fmt.Errorf("cannot use refresh token as access token")
	}
	return s.toClaims(jc)
}

func (s *JWTAuthService) ValidateRefreshToken(_ context.Context, tokenStr string) (*portservice.Claims, error) {
	jc, err := s.parseToken(tokenStr)
	if err != nil {
		return nil, err
	}
	if jc.TokenType != "refresh" {
		return nil, fmt.Errorf("not a refresh token")
	}
	return s.toClaims(jc)
}

// parseToken validates the signature and expiry, returning the raw claims.
func (s *JWTAuthService) parseToken(tokenStr string) (*jwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("token expired")
		}
		return nil, fmt.Errorf("invalid token: %w", err)
	}
	jc, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return jc, nil
}

// toClaims converts internal jwtClaims to the port Claims type.
func (s *JWTAuthService) toClaims(jc *jwtClaims) (*portservice.Claims, error) {
	playerID, err := uuid.Parse(jc.PlayerID)
	if err != nil {
		return nil, fmt.Errorf("invalid player_id in token")
	}
	tenantID, err := uuid.Parse(jc.TenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant_id in token")
	}
	return &portservice.Claims{
		PlayerID: playerID,
		TenantID: tenantID,
		Email:    jc.Email,
		Roles:    jc.Roles,
		Provider: portservice.AuthProviderJWT,
	}, nil
}
