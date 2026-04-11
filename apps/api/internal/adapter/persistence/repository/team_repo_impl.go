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

// teamDialect defines the dialect methods required by the team repository.
// The concrete dialect types (SQLiteDialect, PostgresDialect, MySQLDialect) satisfy
// this interface via their newly added methods.
type teamDialect interface {
	InsertTeam() string
	SelectTeamByID() string
	SelectTeamsByTenant() string
	UpdateTeam() string
	InsertTeamMember() string
	DeleteTeamMember() string
	SelectTeamMembers() string
}

type teamRow struct {
	ID         string         `db:"id"`
	TenantID   string         `db:"tenant_id"`
	Name       string         `db:"name"`
	Slug       sql.NullString `db:"slug"`
	LogoURL    sql.NullString `db:"logo_url"`
	CaptainID  string         `db:"captain_id"`
	GameID     sql.NullString `db:"game_id"`
	MaxMembers int            `db:"max_members"`
	CreatedAt  time.Time      `db:"created_at"`
	UpdatedAt  time.Time      `db:"updated_at"`
}

func (r *teamRow) toEntity() (*entity.Team, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(r.TenantID)
	if err != nil {
		return nil, err
	}
	captainID, err := uuid.Parse(r.CaptainID)
	if err != nil {
		return nil, err
	}

	t := &entity.Team{
		ID:         id,
		TenantID:   tenantID,
		Name:       r.Name,
		Slug:       r.Slug.String,
		LogoURL:    r.LogoURL.String,
		CaptainID:  captainID,
		MaxMembers: r.MaxMembers,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}

	if r.GameID.Valid {
		gid, err := uuid.Parse(r.GameID.String)
		if err != nil {
			return nil, err
		}
		t.GameID = &gid
	}

	return t, nil
}

type teamMemberRow struct {
	TeamID   string    `db:"team_id"`
	PlayerID string    `db:"player_id"`
	Role     string    `db:"role"`
	JoinedAt time.Time `db:"joined_at"`
}

func (r *teamMemberRow) toEntity() (*entity.TeamMember, error) {
	teamID, err := uuid.Parse(r.TeamID)
	if err != nil {
		return nil, err
	}
	playerID, err := uuid.Parse(r.PlayerID)
	if err != nil {
		return nil, err
	}
	return &entity.TeamMember{
		TeamID:   teamID,
		PlayerID: playerID,
		Role:     r.Role,
		JoinedAt: r.JoinedAt,
	}, nil
}

type teamRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
	td      teamDialect
}

func NewTeamRepository(db *sqlx.DB, d dialect.Dialect) *teamRepoImpl {
	td, _ := d.(teamDialect)
	return &teamRepoImpl{db: db, dialect: d, td: td}
}

func (r *teamRepoImpl) Create(ctx context.Context, t *entity.Team) error {
	var gameID any
	if t.GameID != nil {
		gameID = t.GameID.String()
	}
	_, err := r.db.ExecContext(ctx, r.td.InsertTeam(),
		t.ID.String(), t.TenantID.String(), t.Name, t.Slug, t.LogoURL,
		t.CaptainID.String(), gameID, t.MaxMembers,
		t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *teamRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Team, error) {
	var row teamRow
	err := r.db.GetContext(ctx, &row, r.td.SelectTeamByID(), tenantID.String(), id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrTeamNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *teamRepoImpl) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Team, error) {
	var rows []teamRow
	if err := r.db.SelectContext(ctx, &rows, r.td.SelectTeamsByTenant(), tenantID.String(), limit, offset); err != nil {
		return nil, err
	}
	teams := make([]*entity.Team, 0, len(rows))
	for i := range rows {
		t, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}
	return teams, nil
}

func (r *teamRepoImpl) Update(ctx context.Context, t *entity.Team) error {
	_, err := r.db.ExecContext(ctx, r.td.UpdateTeam(),
		t.Name, t.Slug, t.LogoURL, t.MaxMembers, t.UpdatedAt,
		t.TenantID.String(), t.ID.String(),
	)
	return err
}

func (r *teamRepoImpl) AddMember(ctx context.Context, member *entity.TeamMember) error {
	_, err := r.db.ExecContext(ctx, r.td.InsertTeamMember(),
		member.TeamID.String(), member.PlayerID.String(), member.Role, member.JoinedAt,
	)
	return err
}

func (r *teamRepoImpl) RemoveMember(ctx context.Context, teamID, playerID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, r.td.DeleteTeamMember(),
		teamID.String(), playerID.String(),
	)
	return err
}

func (r *teamRepoImpl) ListMembers(ctx context.Context, teamID uuid.UUID) ([]*entity.TeamMember, error) {
	var rows []teamMemberRow
	if err := r.db.SelectContext(ctx, &rows, r.td.SelectTeamMembers(), teamID.String()); err != nil {
		return nil, err
	}
	members := make([]*entity.TeamMember, 0, len(rows))
	for i := range rows {
		m, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}
