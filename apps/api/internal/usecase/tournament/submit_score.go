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

type SubmitScoreInput struct {
	TournamentID uuid.UUID
	MatchID      uuid.UUID
	Score1       int
	Score2       int
}

type SubmitScoreOutput struct {
	Match *entity.Match
}

type SubmitScoreUseCase struct {
	tournamentRepo repository.TournamentRepository
	matchRepo      repository.MatchRepository
}

func NewSubmitScoreUseCase(
	tournamentRepo repository.TournamentRepository,
	matchRepo repository.MatchRepository,
) *SubmitScoreUseCase {
	return &SubmitScoreUseCase{
		tournamentRepo: tournamentRepo,
		matchRepo:      matchRepo,
	}
}

func (uc *SubmitScoreUseCase) Execute(ctx context.Context, input SubmitScoreInput) (*SubmitScoreOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, input.TournamentID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}
	if t.Status != entity.TournamentStatusInProgress {
		return nil, entity.ErrTournamentNotInProgress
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
	if m.Status == entity.MatchStatusCompleted {
		return nil, entity.ErrMatchAlreadyCompleted
	}

	if input.Score1 < 0 || input.Score2 < 0 {
		return nil, entity.ErrInvalidScore
	}
	if input.Score1 == input.Score2 {
		return nil, entity.ErrInvalidScore
	}

	m.Score1 = input.Score1
	m.Score2 = input.Score2
	m.Status = entity.MatchStatusCompleted
	now := time.Now()
	m.CompletedAt = &now
	m.UpdatedAt = now

	// Determine winner
	if input.Score1 > input.Score2 {
		m.WinnerID = m.Player1ID
	} else {
		m.WinnerID = m.Player2ID
	}

	if err := uc.matchRepo.Update(ctx, m); err != nil {
		return nil, fmt.Errorf("update match: %w", err)
	}

	// Advance winner to next match
	if m.NextMatchID != nil && m.WinnerID != nil {
		if err := advanceWinner(ctx, uc.matchRepo, tenantID, m); err != nil {
			return nil, fmt.Errorf("advance winner: %w", err)
		}
	}

	// Check if tournament is complete (all matches completed)
	if err := uc.checkTournamentComplete(ctx, tenantID, t); err != nil {
		return nil, err
	}

	return &SubmitScoreOutput{Match: m}, nil
}

func (uc *SubmitScoreUseCase) checkTournamentComplete(ctx context.Context, tenantID uuid.UUID, t *entity.Tournament) error {
	matches, err := uc.matchRepo.ListByTournament(ctx, tenantID, t.ID)
	if err != nil {
		return err
	}

	for _, m := range matches {
		if m.Status != entity.MatchStatusCompleted && m.Status != entity.MatchStatusBye {
			return nil // Still matches to play
		}
	}

	// All matches done — complete the tournament
	if err := t.Complete(); err != nil {
		return err
	}
	return uc.tournamentRepo.Update(ctx, t)
}
