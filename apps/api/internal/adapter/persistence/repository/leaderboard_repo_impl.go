package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

// leaderboardDialect defines the dialect methods required by the leaderboard repository.
type leaderboardDialect interface {
	UpsertLeaderboard() string
	SelectLeaderboardByGame() string
	SelectLeaderboardPlayerRank() string
	SelectLeaderboardByTournament() string
	SelectLeaderboardPlayerRankByTournament() string
}

type leaderboardRow struct {
	ID        string    `db:"id"`
	TenantID  string    `db:"tenant_id"`
	GameID    string    `db:"game_id"`
	PlayerID  string    `db:"player_id"`
	Score     int64     `db:"score"`
	Rank      int       `db:"rank"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r *leaderboardRow) toEntity() (*entity.LeaderboardEntry, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(r.TenantID)
	if err != nil {
		return nil, err
	}
	gameID, err := uuid.Parse(r.GameID)
	if err != nil {
		return nil, err
	}
	playerID, err := uuid.Parse(r.PlayerID)
	if err != nil {
		return nil, err
	}
	return &entity.LeaderboardEntry{
		ID:        id,
		TenantID:  tenantID,
		GameID:    gameID,
		PlayerID:  playerID,
		Score:     r.Score,
		Rank:      r.Rank,
		UpdatedAt: r.UpdatedAt,
	}, nil
}

type leaderboardRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
	ld      leaderboardDialect
}

func NewLeaderboardRepository(db *sqlx.DB, d dialect.Dialect) *leaderboardRepoImpl {
	ld, _ := d.(leaderboardDialect)
	return &leaderboardRepoImpl{db: db, dialect: d, ld: ld}
}

func (r *leaderboardRepoImpl) Upsert(ctx context.Context, entry *entity.LeaderboardEntry) error {
	_, err := r.db.ExecContext(ctx, r.ld.UpsertLeaderboard(),
		entry.ID.String(), entry.TenantID.String(), entry.GameID.String(),
		entry.PlayerID.String(), entry.Score, entry.Rank, entry.UpdatedAt,
	)
	return err
}

func (r *leaderboardRepoImpl) ListByGame(ctx context.Context, tenantID, gameID uuid.UUID, limit int) ([]entity.LeaderboardEntry, error) {
	var rows []leaderboardRow
	if err := r.db.SelectContext(ctx, &rows, r.ld.SelectLeaderboardByGame(), tenantID.String(), gameID.String(), limit); err != nil {
		return nil, err
	}
	entries := make([]entity.LeaderboardEntry, 0, len(rows))
	for i := range rows {
		e, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, nil
}

func (r *leaderboardRepoImpl) GetPlayerRank(ctx context.Context, tenantID, gameID, playerID uuid.UUID) (*entity.LeaderboardEntry, error) {
	var row leaderboardRow
	err := r.db.GetContext(ctx, &row, r.ld.SelectLeaderboardPlayerRank(), tenantID.String(), gameID.String(), playerID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *leaderboardRepoImpl) ListByTournament(ctx context.Context, tenantID, gameID uuid.UUID, limit int) ([]entity.LeaderboardEntry, error) {
	var rows []leaderboardRow
	if err := r.db.SelectContext(ctx, &rows, r.ld.SelectLeaderboardByTournament(), tenantID.String(), gameID.String(), limit); err != nil {
		return nil, err
	}
	entries := make([]entity.LeaderboardEntry, 0, len(rows))
	for i := range rows {
		e, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
	}
	return entries, nil
}

func (r *leaderboardRepoImpl) GetPlayerRankByTournament(ctx context.Context, tenantID, gameID, playerID uuid.UUID) (*entity.LeaderboardEntry, error) {
	var row leaderboardRow
	err := r.db.GetContext(ctx, &row, r.ld.SelectLeaderboardPlayerRankByTournament(), tenantID.String(), gameID.String(), playerID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return row.toEntity()
}
