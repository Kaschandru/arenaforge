package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type RegisterInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

type RegisterOutput struct {
	Player       *entity.Player `json:"player"`
	Token        string         `json:"token"`
	RefreshToken string         `json:"refresh_token"`
}

type RegisterUseCase struct {
	playerRepo  portrepo.PlayerRepository
	authService portservice.AuthService
}

func NewRegisterUseCase(playerRepo portrepo.PlayerRepository, authService portservice.AuthService) *RegisterUseCase {
	return &RegisterUseCase{playerRepo: playerRepo, authService: authService}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, fmt.Errorf("register: tenant ID missing from context")
	}

	if input.Email == "" || input.Password == "" || input.DisplayName == "" {
		return nil, fmt.Errorf("email, password, and displayName are required")
	}
	if len(input.Password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}

	// Check for existing email
	_, err := uc.playerRepo.GetByEmail(ctx, tenantID, input.Email)
	if err == nil {
		return nil, entity.ErrEmailAlreadyExists
	}
	if !errors.Is(err, entity.ErrPlayerNotFound) {
		return nil, fmt.Errorf("register check email: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	player := &entity.Player{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Email:        input.Email,
		Username:     input.DisplayName,
		PasswordHash: string(hash),
		Roles:        []string{"player"},
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := uc.playerRepo.Create(ctx, player); err != nil {
		return nil, fmt.Errorf("create player: %w", err)
	}

	claims := portservice.Claims{
		PlayerID: player.ID,
		TenantID: tenantID,
		Email:    player.Email,
		Roles:    player.Roles,
	}
	token, err := uc.authService.GenerateToken(ctx, claims)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}
	refreshToken, err := uc.authService.GenerateRefreshToken(ctx, claims)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	return &RegisterOutput{Player: player, Token: token, RefreshToken: refreshToken}, nil
}
