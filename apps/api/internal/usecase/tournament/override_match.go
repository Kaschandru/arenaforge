package tournament

import (
	"context"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type OverrideMatchInput struct {
	TournamentID uuid.UUID
	MatchID      uuid.UUID
	WinnerID     uuid.UUID
	Score1       int
	Score2       int
}

type OverrideMatchOutput struct {
	Match *entity.Match
}

type OverrideMatchUseCase struct {
	tournamentRepo repository.TournamentRepository
	matchRepo      repository.MatchRepository
}

func NewOverrideMatchUseCase(
	tournamentRepo repository.TournamentRepository,
	matchRepo repository.MatchRepository,
) *OverrideMatchUseCase {
	return &OverrideMatchUseCase{
		tournamentRepo: tournamentRepo,
		matchRepo:      matchRepo,
	}
}

func (uc *OverrideMatchUseCase) Execute(ctx context.Context, input OverrideMatchInput) (*OverrideMatchOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.TournamentID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	m, err := uc.matchRepo.GetByID(ctx, tenantID, input.MatchID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, entity.ErrMatchNotFound
	}
	if m.TournamentID != input.TournamentID {
		return nil, entity.ErrMatchNotFound
	}

	// Validate winner is one of the players
	if m.Player1ID != nil && input.WinnerID == *m.Player1ID {
		// valid
	} else if m.Player2ID != nil && input.WinnerID == *m.Player2ID {
		// valid
	} else {
		return nil, fmt.Errorf("winner must be one of the match players")
	}

	m.WinnerID = &input.WinnerID
	m.Score1 = input.Score1
	m.Score2 = input.Score2
	m.Status = entity.MatchStatusCompleted
	now := time.Now()
	m.CompletedAt = &now
	m.UpdatedAt = now

	if err := uc.matchRepo.Update(ctx, m); err != nil {
		return nil, fmt.Errorf("update match: %w", err)
	}

	// Advance winner to next match
	if m.NextMatchID != nil {
		if err := advanceWinner(ctx, uc.matchRepo, tenantID, m); err != nil {
			return nil, fmt.Errorf("advance winner: %w", err)
		}
	}

	return &OverrideMatchOutput{Match: m}, nil
}
