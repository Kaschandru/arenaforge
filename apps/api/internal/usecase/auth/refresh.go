package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type RefreshInput struct {
	RefreshToken string `json:"refreshToken"`
}

type RefreshOutput struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshUseCase struct {
	playerRepo  portrepo.PlayerRepository
	authService portservice.AuthService
}

func NewRefreshUseCase(playerRepo portrepo.PlayerRepository, authService portservice.AuthService) *RefreshUseCase {
	return &RefreshUseCase{playerRepo: playerRepo, authService: authService}
}

func (uc *RefreshUseCase) Execute(ctx context.Context, input RefreshInput) (*RefreshOutput, error) {
	claims, err := uc.authService.ValidateRefreshToken(ctx, input.RefreshToken)
	if err != nil {
		return nil, entity.ErrInvalidRefreshToken
	}

	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("refresh: tenant ID missing from context")
	}

	// Verify player still exists and is active in this tenant
	player, err := uc.playerRepo.GetByID(ctx, tenantID, claims.PlayerID)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return nil, entity.ErrInvalidRefreshToken
		}
		return nil, fmt.Errorf("refresh lookup: %w", err)
	}

	newClaims := portservice.Claims{
		PlayerID: player.ID,
		TenantID: tenantID,
		Email:    player.Email,
		Roles:    player.Roles,
	}
	token, err := uc.authService.GenerateToken(ctx, newClaims)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}
	refreshToken, err := uc.authService.GenerateRefreshToken(ctx, newClaims)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	return &RefreshOutput{Token: token, RefreshToken: refreshToken}, nil
}
