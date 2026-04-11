package leaderboard

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetTournamentLeaderboardInput struct {
	GameID uuid.UUID
	Limit  int
}

type GetTournamentLeaderboardUseCase struct {
	leaderboard portrepo.LeaderboardRepository
}

func NewGetTournamentLeaderboardUseCase(leaderboard portrepo.LeaderboardRepository) *GetTournamentLeaderboardUseCase {
	return &GetTournamentLeaderboardUseCase{leaderboard: leaderboard}
}

func (uc *GetTournamentLeaderboardUseCase) Execute(ctx context.Context, in GetTournamentLeaderboardInput) ([]entity.LeaderboardEntry, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	if in.Limit <= 0 || in.Limit > 100 {
		in.Limit = 50
	}
	return uc.leaderboard.ListByGame(ctx, tenantID, in.GameID, in.Limit)
}
