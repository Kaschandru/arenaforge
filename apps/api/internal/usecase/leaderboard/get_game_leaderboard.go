package leaderboard

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetGameLeaderboardUseCase struct {
	leaderboard portrepo.LeaderboardRepository
}

func NewGetGameLeaderboardUseCase(leaderboard portrepo.LeaderboardRepository) *GetGameLeaderboardUseCase {
	return &GetGameLeaderboardUseCase{leaderboard: leaderboard}
}

func (uc *GetGameLeaderboardUseCase) Execute(ctx context.Context, gameID uuid.UUID, limit int) ([]entity.LeaderboardEntry, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return uc.leaderboard.ListByGame(ctx, tenantID, gameID, limit)
}
