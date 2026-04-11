package jam

import (
	"context"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type ConvertToTournamentInput struct {
	JamID        uuid.UUID `json:"jam_id"`
	SubmissionID uuid.UUID `json:"submission_id"`
}

type ConvertToTournamentOutput struct {
	Tournament *entity.Tournament `json:"tournament"`
}

type ConvertToTournamentUseCase struct {
	jamRepo        repository.JamRepository
	tournamentRepo repository.TournamentRepository
}

func NewConvertToTournamentUseCase(
	jamRepo repository.JamRepository,
	tournamentRepo repository.TournamentRepository,
) *ConvertToTournamentUseCase {
	return &ConvertToTournamentUseCase{
		jamRepo:        jamRepo,
		tournamentRepo: tournamentRepo,
	}
}

func (uc *ConvertToTournamentUseCase) Execute(ctx context.Context, input ConvertToTournamentInput) (*ConvertToTournamentOutput, error) {
	tenantID := tenant.FromContext(ctx)

	// Verify jam exists
	jam, err := uc.jamRepo.GetByID(ctx, tenantID, input.JamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	// Verify submission exists
	sub, err := uc.jamRepo.GetSubmission(ctx, input.SubmissionID)
	if err != nil {
		return nil, fmt.Errorf("get submission: %w", err)
	}
	if sub == nil {
		return nil, entity.ErrSubmissionNotFound
	}

	now := time.Now()
	t := &entity.Tournament{
		ID:          uuid.New(),
		TenantID:    tenantID,
		GameID:      sub.GameID,
		Name:        sub.Title + " Tournament",
		Description: fmt.Sprintf("Tournament created from jam submission: %s", sub.Title),
		Status:      entity.TournamentStatusDraft,
		BracketType: entity.BracketSingleElim,
		MaxPlayers:  16,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.tournamentRepo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create tournament: %w", err)
	}

	return &ConvertToTournamentOutput{Tournament: t}, nil
}
