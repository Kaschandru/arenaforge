package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

type registrationRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewRegistrationRepository(db *sqlx.DB, d dialect.Dialect) *registrationRepoImpl {
	return &registrationRepoImpl{db: db, dialect: d}
}

func (r *registrationRepoImpl) Create(ctx context.Context, reg *entity.TournamentRegistration) error {
	query := r.dialect.InsertRegistration()
	_, err := r.db.ExecContext(ctx, query,
		reg.ID, reg.TournamentID, reg.PlayerID, reg.Status, reg.Seed, reg.RegisteredAt,
	)
	return err
}

func (r *registrationRepoImpl) GetByTournamentAndPlayer(ctx context.Context, tournamentID, playerID uuid.UUID) (*entity.TournamentRegistration, error) {
	query := r.dialect.SelectRegistrationByTournamentAndPlayer()
	var reg entity.TournamentRegistration
	err := r.db.GetContext(ctx, &reg, query, tournamentID, playerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &reg, nil
}

func (r *registrationRepoImpl) ListByTournament(ctx context.Context, tournamentID uuid.UUID) ([]*entity.TournamentRegistration, error) {
	query := r.dialect.SelectRegistrationsByTournament()
	var regs []*entity.TournamentRegistration
	err := r.db.SelectContext(ctx, &regs, query, tournamentID)
	if err != nil {
		return nil, err
	}
	return regs, nil
}

func (r *registrationRepoImpl) Delete(ctx context.Context, tournamentID, playerID uuid.UUID) error {
	query := r.dialect.DeleteRegistration()
	result, err := r.db.ExecContext(ctx, query, tournamentID, playerID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return entity.ErrRegistrationNotFound
	}
	return nil
}

func (r *registrationRepoImpl) UpdateSeed(ctx context.Context, id uuid.UUID, seed int) error {
	query := r.dialect.UpdateRegistrationSeed()
	_, err := r.db.ExecContext(ctx, query, seed, id)
	return err
}
