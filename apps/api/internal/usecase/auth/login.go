package auth

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginOutput struct {
	Player *entity.Player `json:"player"`
	Token  string         `json:"token"`
}

type LoginUseCase struct {
	playerRepo  portrepo.PlayerRepository
	authService portservice.AuthService
}

func NewLoginUseCase(playerRepo portrepo.PlayerRepository, authService portservice.AuthService) *LoginUseCase {
	return &LoginUseCase{playerRepo: playerRepo, authService: authService}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("login: tenant ID missing from context")
	}

	player, err := uc.playerRepo.GetByEmail(ctx, tenantID, input.Email)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return nil, entity.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("login lookup: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(player.PasswordHash), []byte(input.Password)); err != nil {
		return nil, entity.ErrInvalidCredentials
	}

	token, err := uc.authService.GenerateToken(ctx, portservice.Claims{
		PlayerID: player.ID,
		TenantID: tenantID,
		Email:    player.Email,
		Roles:    player.Roles,
	})
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &LoginOutput{Player: player, Token: token}, nil
}
