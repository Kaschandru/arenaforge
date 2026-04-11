package leaderboard

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetMyRankUseCase struct {
	leaderboard portrepo.LeaderboardRepository
}

func NewGetMyRankUseCase(leaderboard portrepo.LeaderboardRepository) *GetMyRankUseCase {
	return &GetMyRankUseCase{leaderboard: leaderboard}
}

func (uc *GetMyRankUseCase) Execute(ctx context.Context, gameID, playerID uuid.UUID) (*entity.LeaderboardEntry, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}
	return uc.leaderboard.GetPlayerRank(ctx, tenantID, gameID, playerID)
}
