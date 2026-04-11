package player

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type UpdateProfileInput struct {
	PlayerID    uuid.UUID
	DisplayName string
	Bio         string
	AvatarURL   string
}

type UpdateProfileUseCase struct {
	players portrepo.PlayerRepository
}

func NewUpdateProfileUseCase(players portrepo.PlayerRepository) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{players: players}
}

func (uc *UpdateProfileUseCase) Execute(ctx context.Context, in UpdateProfileInput) (*entity.Player, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}

	// Verify the player exists
	_, err := uc.players.GetByID(ctx, tenantID, in.PlayerID)
	if err != nil {
		return nil, err
	}

	if err := uc.players.UpdateProfile(ctx, tenantID, in.PlayerID, in.DisplayName, in.Bio, in.AvatarURL); err != nil {
		return nil, err
	}

	// Return the updated player
	return uc.players.GetByID(ctx, tenantID, in.PlayerID)
}
