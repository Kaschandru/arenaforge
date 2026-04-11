package tournament

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type GetBracketOutput struct {
	Tournament *entity.Tournament
	Matches    []entity.Match
}

type GetBracketUseCase struct {
	tournamentRepo repository.TournamentRepository
	matchRepo      repository.MatchRepository
}

func NewGetBracketUseCase(
	tournamentRepo repository.TournamentRepository,
	matchRepo repository.MatchRepository,
) *GetBracketUseCase {
	return &GetBracketUseCase{
		tournamentRepo: tournamentRepo,
		matchRepo:      matchRepo,
	}
}

func (uc *GetBracketUseCase) Execute(ctx context.Context, tournamentID uuid.UUID) (*GetBracketOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, tournamentID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	matches, err := uc.matchRepo.ListByTournament(ctx, tenantID, tournamentID)
	if err != nil {
		return nil, err
	}

	return &GetBracketOutput{
		Tournament: t,
		Matches:    matches,
	}, nil
}
