package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/google/uuid"
)

// TournamentRepository defines the contract for tournament data access.
// Implementations can be PostgreSQL, MySQL, SQLite, or any relational DB.
type TournamentRepository interface {
	Create(ctx context.Context, tournament *entity.Tournament) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Tournament, error)
	List(ctx context.Context, tenantID uuid.UUID, filter TournamentFilter, page pagination.Params) (*pagination.Result[entity.Tournament], error)
	Update(ctx context.Context, tournament *entity.Tournament) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

type TournamentFilter struct {
	Status  *entity.TournamentStatus
	GameID  *uuid.UUID
	Search  *string
}
