package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/google/uuid"
)

type MatchRepository interface {
	Create(ctx context.Context, match *entity.Match) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Match, error)
	ListByTournament(ctx context.Context, tenantID, tournamentID uuid.UUID) ([]entity.Match, error)
	Update(ctx context.Context, match *entity.Match) error
}
