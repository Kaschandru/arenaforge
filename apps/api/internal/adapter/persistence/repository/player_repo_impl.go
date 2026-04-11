package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
)

// playerRow is used for scanning — Roles is stored as JSON text in SQLite,
// so we unmarshal it after the scan.
type playerRow struct {
	ID           string         `db:"id"`
	TenantID     string         `db:"tenant_id"`
	Email        string         `db:"email"`
	Username     string         `db:"username"`
	PasswordHash string         `db:"password_hash"`
	Roles        string         `db:"roles"` // JSON array: ["player"]
	AvatarURL    sql.NullString `db:"avatar_url"`
	DisplayName  sql.NullString `db:"display_name"`
	Bio          sql.NullString `db:"bio"`
	Stats        string         `db:"stats"`       // JSON object
	EloRatings   string         `db:"elo_ratings"`  // JSON object
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}

func (r *playerRow) toEntity() (*entity.Player, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(r.TenantID)
	if err != nil {
		return nil, err
	}
	var roles []string
	if err := json.Unmarshal([]byte(r.Roles), &roles); err != nil {
		roles = []string{"player"}
	}
	var stats map[string]any
	if r.Stats != "" {
		_ = json.Unmarshal([]byte(r.Stats), &stats)
	}
	if stats == nil {
		stats = map[string]any{}
	}

	var eloRatings map[string]any
	if r.EloRatings != "" {
		_ = json.Unmarshal([]byte(r.EloRatings), &eloRatings)
	}
	if eloRatings == nil {
		eloRatings = map[string]any{}
	}

	return &entity.Player{
		ID:           id,
		TenantID:     tenantID,
		Email:        r.Email,
		Username:     r.Username,
		PasswordHash: r.PasswordHash,
		Roles:        roles,
		AvatarURL:    r.AvatarURL.String,
		DisplayName:  r.DisplayName.String,
		Bio:          r.Bio.String,
		Stats:        stats,
		EloRatings:   eloRatings,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}, nil
}

type playerRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewPlayerRepository(db *sqlx.DB, d dialect.Dialect) *playerRepoImpl {
	return &playerRepoImpl{db: db, dialect: d}
}

func (r *playerRepoImpl) Create(ctx context.Context, p *entity.Player) error {
	rolesJSON, err := json.Marshal(p.Roles)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, r.dialect.InsertPlayer(),
		p.ID.String(), p.TenantID.String(), p.Email, p.Username,
		p.PasswordHash, string(rolesJSON), p.AvatarURL,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *playerRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Player, error) {
	var row playerRow
	err := r.db.GetContext(ctx, &row, r.dialect.SelectPlayerByID(), tenantID.String(), id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrPlayerNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *playerRepoImpl) GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*entity.Player, error) {
	var row playerRow
	err := r.db.GetContext(ctx, &row, r.dialect.SelectPlayerByEmail(), tenantID.String(), email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrPlayerNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *playerRepoImpl) Update(ctx context.Context, p *entity.Player) error {
	_, err := r.db.ExecContext(ctx, r.dialect.UpdatePlayer(),
		p.Username, p.AvatarURL, p.UpdatedAt,
		p.TenantID.String(), p.ID.String(),
	)
	return err
}

func (r *playerRepoImpl) UpdateRoles(ctx context.Context, tenantID, id uuid.UUID, roles []string) error {
	rolesJSON, err := json.Marshal(roles)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, r.dialect.UpdatePlayerRoles(),
		string(rolesJSON), time.Now().UTC(),
		tenantID.String(), id.String(),
	)
	return err
}

// playerProfileDialect defines the dialect method for profile updates.
type playerProfileDialect interface {
	UpdatePlayerProfile() string
}

func (r *playerRepoImpl) UpdateProfile(ctx context.Context, tenantID, id uuid.UUID, displayName, bio, avatarURL string) error {
	pd, _ := r.dialect.(playerProfileDialect)
	_, err := r.db.ExecContext(ctx, pd.UpdatePlayerProfile(),
		displayName, bio, avatarURL, time.Now().UTC(),
		tenantID.String(), id.String(),
	)
	return err
}

func (r *playerRepoImpl) ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Player, error) {
	var rows []playerRow
	if err := r.db.SelectContext(ctx, &rows, r.dialect.SelectPlayersByTenant(), tenantID.String(), limit, offset); err != nil {
		return nil, err
	}
	players := make([]*entity.Player, 0, len(rows))
	for i := range rows {
		p, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, nil
}
