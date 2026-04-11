package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

type matchRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewMatchRepository(db *sqlx.DB, d dialect.Dialect) *matchRepoImpl {
	return &matchRepoImpl{db: db, dialect: d}
}

func (r *matchRepoImpl) Create(ctx context.Context, m *entity.Match) error {
	query := r.dialect.InsertMatch()

	metadataJSON, err := json.Marshal(m.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	var p1, p2, nextMatch sql.NullString
	if m.Player1ID != nil {
		p1 = sql.NullString{String: m.Player1ID.String(), Valid: true}
	}
	if m.Player2ID != nil {
		p2 = sql.NullString{String: m.Player2ID.String(), Valid: true}
	}
	if m.NextMatchID != nil {
		nextMatch = sql.NullString{String: m.NextMatchID.String(), Valid: true}
	}

	_, err = r.db.ExecContext(ctx, query,
		m.ID, m.TenantID, m.TournamentID, m.Round, m.Position, m.BracketSide,
		p1, p2, m.Status, nextMatch, string(metadataJSON),
		m.CreatedAt, m.UpdatedAt,
	)
	return err
}

func (r *matchRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Match, error) {
	query := r.dialect.SelectMatchByID()

	var row matchRow
	err := r.db.GetContext(ctx, &row, query, tenantID, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return row.toEntity(), nil
}

func (r *matchRepoImpl) ListByTournament(ctx context.Context, tenantID, tournamentID uuid.UUID) ([]entity.Match, error) {
	query := r.dialect.SelectMatchesByTournament()

	var rows []matchRow
	err := r.db.SelectContext(ctx, &rows, query, tenantID, tournamentID)
	if err != nil {
		return nil, err
	}

	matches := make([]entity.Match, len(rows))
	for i, row := range rows {
		matches[i] = *row.toEntity()
	}
	return matches, nil
}

func (r *matchRepoImpl) Update(ctx context.Context, m *entity.Match) error {
	query := r.dialect.UpdateMatch()

	metadataJSON, err := json.Marshal(m.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	var p1, p2, winner, nextMatch sql.NullString
	if m.Player1ID != nil {
		p1 = sql.NullString{String: m.Player1ID.String(), Valid: true}
	}
	if m.Player2ID != nil {
		p2 = sql.NullString{String: m.Player2ID.String(), Valid: true}
	}
	if m.WinnerID != nil {
		winner = sql.NullString{String: m.WinnerID.String(), Valid: true}
	}
	if m.NextMatchID != nil {
		nextMatch = sql.NullString{String: m.NextMatchID.String(), Valid: true}
	}
	_ = nextMatch // nextMatch not in UPDATE query

	_, err = r.db.ExecContext(ctx, query,
		p1, p2, winner, m.Score1, m.Score2, m.Status,
		m.StartedAt, m.CompletedAt, string(metadataJSON), m.UpdatedAt,
		m.TenantID, m.ID,
	)
	return err
}

// matchRow is a DB scan target that handles nullable UUID columns.
type matchRow struct {
	ID           uuid.UUID       `db:"id"`
	TenantID     uuid.UUID       `db:"tenant_id"`
	TournamentID uuid.UUID       `db:"tournament_id"`
	Round        int             `db:"round"`
	Position     int             `db:"position"`
	BracketSide  string          `db:"bracket_side"`
	Player1ID    sql.NullString  `db:"player1_id"`
	Player2ID    sql.NullString  `db:"player2_id"`
	WinnerID     sql.NullString  `db:"winner_id"`
	Score1       int             `db:"score1"`
	Score2       int             `db:"score2"`
	Status       string          `db:"status"`
	NextMatchID  sql.NullString  `db:"next_match_id"`
	ScheduledAt  *sql.NullTime   `db:"scheduled_at"`
	StartedAt    *sql.NullTime   `db:"started_at"`
	CompletedAt  *sql.NullTime   `db:"completed_at"`
	Metadata     sql.NullString  `db:"metadata"`
	CreatedAt    sql.NullTime    `db:"created_at"`
	UpdatedAt    sql.NullTime    `db:"updated_at"`
}

func (row *matchRow) toEntity() *entity.Match {
	m := &entity.Match{
		ID:           row.ID,
		TenantID:     row.TenantID,
		TournamentID: row.TournamentID,
		Round:        row.Round,
		Position:     row.Position,
		BracketSide:  row.BracketSide,
		Score1:       row.Score1,
		Score2:       row.Score2,
		Status:       entity.MatchStatus(row.Status),
	}

	if row.Player1ID.Valid {
		id, _ := uuid.Parse(row.Player1ID.String)
		m.Player1ID = &id
	}
	if row.Player2ID.Valid {
		id, _ := uuid.Parse(row.Player2ID.String)
		m.Player2ID = &id
	}
	if row.WinnerID.Valid {
		id, _ := uuid.Parse(row.WinnerID.String)
		m.WinnerID = &id
	}
	if row.NextMatchID.Valid {
		id, _ := uuid.Parse(row.NextMatchID.String)
		m.NextMatchID = &id
	}
	if row.ScheduledAt != nil && row.ScheduledAt.Valid {
		m.ScheduledAt = &row.ScheduledAt.Time
	}
	if row.StartedAt != nil && row.StartedAt.Valid {
		m.StartedAt = &row.StartedAt.Time
	}
	if row.CompletedAt != nil && row.CompletedAt.Valid {
		m.CompletedAt = &row.CompletedAt.Time
	}
	if row.CreatedAt.Valid {
		m.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		m.UpdatedAt = row.UpdatedAt.Time
	}

	m.Metadata = make(map[string]any)
	if row.Metadata.Valid && row.Metadata.String != "" {
		_ = json.Unmarshal([]byte(row.Metadata.String), &m.Metadata)
	}

	return m
}
