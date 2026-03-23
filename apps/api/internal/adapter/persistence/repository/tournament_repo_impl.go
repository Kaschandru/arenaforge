package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type tournamentRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewTournamentRepository(db *sqlx.DB, d dialect.Dialect) *tournamentRepoImpl {
	return &tournamentRepoImpl{db: db, dialect: d}
}

func (r *tournamentRepoImpl) Create(ctx context.Context, t *entity.Tournament) error {
	query := r.dialect.InsertTournament()
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.TenantID, t.GameID, t.Name, t.Description,
		t.Status, t.BracketType, t.MaxPlayers, t.EntryFee,
		t.PrizePool, t.StartAt, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *tournamentRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Tournament, error) {
	// ALWAYS filter by tenant_id — this is the shared-mode isolation guarantee
	query := r.dialect.SelectTournamentByID()
	var t entity.Tournament
	err := r.db.GetContext(ctx, &t, query, tenantID, id)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tournamentRepoImpl) List(
	ctx context.Context,
	tenantID uuid.UUID,
	_ portrepo.TournamentFilter,
	page pagination.Params,
) (*pagination.Result[entity.Tournament], error) {
	query := fmt.Sprintf(
		"SELECT * FROM tournaments WHERE tenant_id = %s ORDER BY created_at DESC LIMIT %s OFFSET %s",
		r.dialect.Placeholder(1), r.dialect.Placeholder(2), r.dialect.Placeholder(3),
	)
	var tournaments []entity.Tournament
	err := r.db.SelectContext(ctx, &tournaments, query, tenantID, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	return &pagination.Result[entity.Tournament]{Items: tournaments}, nil
}

func (r *tournamentRepoImpl) Update(ctx context.Context, t *entity.Tournament) error {
	query := r.dialect.UpdateTournament()
	_, err := r.db.ExecContext(ctx, query,
		t.TenantID, t.ID, t.Name, t.Description, t.Status,
		t.BracketType, t.MaxPlayers, t.EntryFee, t.PrizePool,
		t.StartAt, t.UpdatedAt,
	)
	return err
}

func (r *tournamentRepoImpl) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := r.dialect.DeleteTournament()
	_, err := r.db.ExecContext(ctx, query, tenantID, id)
	return err
}
