package repository

import (
	"context"
	"database/sql"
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
	query := r.dialect.SelectTournamentByID()
	var t entity.Tournament
	err := r.db.GetContext(ctx, &t, query, tenantID, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *tournamentRepoImpl) GetBySlug(ctx context.Context, tenantID uuid.UUID, slug string) (*entity.Tournament, error) {
	query := r.dialect.SelectTournamentBySlug()
	var t entity.Tournament
	err := r.db.GetContext(ctx, &t, query, tenantID, slug)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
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
	countQuery := r.dialect.SelectTournamentsCountByTenant()
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, tenantID); err != nil {
		return nil, fmt.Errorf("count tournaments: %w", err)
	}

	query := r.dialect.SelectTournamentsByTenant()
	var tournaments []entity.Tournament
	err := r.db.SelectContext(ctx, &tournaments, query, tenantID, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}

	totalPages := total / page.Limit
	if total%page.Limit > 0 {
		totalPages++
	}

	return &pagination.Result[entity.Tournament]{
		Items:      tournaments,
		Total:      total,
		Page:       page.Page,
		Limit:      page.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *tournamentRepoImpl) Update(ctx context.Context, t *entity.Tournament) error {
	query := r.dialect.UpdateTournament()
	_, err := r.db.ExecContext(ctx, query,
		t.Name, t.Description, t.Status,
		t.BracketType, t.MaxPlayers, t.EntryFee, t.PrizePool,
		t.StartAt, t.UpdatedAt,
		t.TenantID, t.ID,
	)
	return err
}

func (r *tournamentRepoImpl) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := r.dialect.DeleteTournament()
	_, err := r.db.ExecContext(ctx, query, tenantID, id)
	return err
}

func (r *tournamentRepoImpl) CountRegistrations(ctx context.Context, tournamentID uuid.UUID) (int, error) {
	query := r.dialect.CountRegistrations()
	var count int
	err := r.db.GetContext(ctx, &count, query, tournamentID)
	return count, err
}
