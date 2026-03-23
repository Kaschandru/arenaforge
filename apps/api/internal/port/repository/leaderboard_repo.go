package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type LeaderboardRepository interface {
	Upsert(ctx context.Context, entry *entity.LeaderboardEntry) error
	ListByGame(ctx context.Context, tenantID, gameID uuid.UUID, limit int) ([]entity.LeaderboardEntry, error)
	GetPlayerRank(ctx context.Context, tenantID, gameID, playerID uuid.UUID) (*entity.LeaderboardEntry, error)
}
