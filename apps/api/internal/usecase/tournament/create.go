package tournament

import (
	"context"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CreateInput struct {
	GameID      uuid.UUID
	Name        string
	Description string
	BracketType entity.BracketType
	MaxPlayers  int
	EntryFee    int64
	StartAt     time.Time
}

type CreateOutput struct {
	Tournament *entity.Tournament
}

type CreateUseCase struct {
	tournamentRepo repository.TournamentRepository
	gameRepo       repository.GameRepository
	eventBus       portservice.EventBus
}

func NewCreateUseCase(
	tournamentRepo repository.TournamentRepository,
	gameRepo repository.GameRepository,
	eventBus portservice.EventBus,
) *CreateUseCase {
	return &CreateUseCase{
		tournamentRepo: tournamentRepo,
		gameRepo:       gameRepo,
		eventBus:       eventBus,
	}
}

func (uc *CreateUseCase) Execute(ctx context.Context, input CreateInput) (*CreateOutput, error) {
	tenantID := tenant.FromContext(ctx)

	game, err := uc.gameRepo.GetByID(ctx, tenantID, input.GameID)
	if err != nil {
		return nil, err
	}
	if game == nil {
		return nil, entity.ErrGameNotFound
	}

	now := time.Now()
	t := &entity.Tournament{
		ID:          uuid.New(),
		TenantID:    tenantID,
		GameID:      input.GameID,
		Name:        input.Name,
		Description: input.Description,
		Status:      entity.TournamentStatusDraft,
		BracketType: input.BracketType,
		MaxPlayers:  input.MaxPlayers,
		EntryFee:    input.EntryFee,
		StartAt:     input.StartAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.tournamentRepo.Create(ctx, t); err != nil {
		return nil, err
	}

	_ = uc.eventBus.Publish(ctx, "tournament.created", t)

	return &CreateOutput{Tournament: t}, nil
}
