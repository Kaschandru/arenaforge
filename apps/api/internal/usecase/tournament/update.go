package tournament

import (
	"context"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type UpdateInput struct {
	ID          uuid.UUID
	Name        string
	Description string
	BracketType entity.BracketType
	MaxPlayers  int
	EntryFee    int64
	PrizePool   int64
	StartAt     time.Time
}

type UpdateOutput struct {
	Tournament *entity.Tournament
}

type UpdateUseCase struct {
	tournamentRepo repository.TournamentRepository
}

func NewUpdateUseCase(tournamentRepo repository.TournamentRepository) *UpdateUseCase {
	return &UpdateUseCase{tournamentRepo: tournamentRepo}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, input UpdateInput) (*UpdateOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.ID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	if input.Name != "" {
		t.Name = input.Name
	}
	if input.Description != "" {
		t.Description = input.Description
	}
	if input.BracketType != "" {
		t.BracketType = input.BracketType
	}
	if input.MaxPlayers > 0 {
		t.MaxPlayers = input.MaxPlayers
	}
	if input.EntryFee >= 0 {
		t.EntryFee = input.EntryFee
	}
	if input.PrizePool >= 0 {
		t.PrizePool = input.PrizePool
	}
	if !input.StartAt.IsZero() {
		t.StartAt = input.StartAt
	}
	t.UpdatedAt = time.Now()

	if err := uc.tournamentRepo.Update(ctx, t); err != nil {
		return nil, err
	}

	return &UpdateOutput{Tournament: t}, nil
}
