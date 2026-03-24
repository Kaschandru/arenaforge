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
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type gameRow struct {
	ID            string         `db:"id"`
	TenantID      string         `db:"tenant_id"`
	Title         string         `db:"title"`
	Slug          string         `db:"slug"`
	Description   sql.NullString `db:"description"`
	Genre         string         `db:"genre"`
	PlatformTags  string         `db:"platform_tags"`
	Status        string         `db:"status"`
	ThumbnailURL  sql.NullString `db:"thumbnail_url"`
	Screenshots   string         `db:"screenshots"`
	ActiveBuildID sql.NullString `db:"active_build_id"`
	Settings      string         `db:"settings"`
	CreatedBy     sql.NullString `db:"created_by"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
}

func (r *gameRow) toEntity() (*entity.Game, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	tenantID, err := uuid.Parse(r.TenantID)
	if err != nil {
		return nil, err
	}

	var genre []string
	if r.Genre != "" && r.Genre != "null" {
		_ = json.Unmarshal([]byte(r.Genre), &genre)
	}
	var platformTags []string
	if r.PlatformTags != "" && r.PlatformTags != "null" {
		_ = json.Unmarshal([]byte(r.PlatformTags), &platformTags)
	}
	var screenshots []string
	if r.Screenshots != "" && r.Screenshots != "null" {
		_ = json.Unmarshal([]byte(r.Screenshots), &screenshots)
	}
	settings := map[string]any{}
	if r.Settings != "" && r.Settings != "null" {
		_ = json.Unmarshal([]byte(r.Settings), &settings)
	}

	g := &entity.Game{
		ID:           id,
		TenantID:     tenantID,
		Title:        r.Title,
		Slug:         r.Slug,
		Description:  r.Description.String,
		Genre:        genre,
		PlatformTags: platformTags,
		Status:       entity.GameStatus(r.Status),
		ThumbnailURL: r.ThumbnailURL.String,
		Screenshots:  screenshots,
		Settings:     settings,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
	if r.ActiveBuildID.Valid && r.ActiveBuildID.String != "" {
		bid, err := uuid.Parse(r.ActiveBuildID.String)
		if err == nil {
			g.ActiveBuildID = &bid
		}
	}
	if r.CreatedBy.Valid && r.CreatedBy.String != "" {
		cby, err := uuid.Parse(r.CreatedBy.String)
		if err == nil {
			g.CreatedBy = cby
		}
	}
	return g, nil
}

type buildRow struct {
	ID         string    `db:"id"`
	GameID     string    `db:"game_id"`
	Version    string    `db:"version"`
	BuildURL   string    `db:"build_url"`
	SizeBytes  int64     `db:"size_bytes"`
	Checksum   string    `db:"checksum"`
	EntryPoint string    `db:"entry_point"`
	Status     string    `db:"status"`
	UploadedAt time.Time `db:"uploaded_at"`
}

func (r *buildRow) toEntity() (*entity.GameBuild, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return nil, err
	}
	gameID, err := uuid.Parse(r.GameID)
	if err != nil {
		return nil, err
	}
	return &entity.GameBuild{
		ID:         id,
		GameID:     gameID,
		Version:    r.Version,
		BuildURL:   r.BuildURL,
		SizeBytes:  r.SizeBytes,
		Checksum:   r.Checksum,
		EntryPoint: r.EntryPoint,
		Status:     entity.BuildStatus(r.Status),
		UploadedAt: r.UploadedAt,
	}, nil
}

type gameRepoImpl struct {
	db      *sqlx.DB
	dialect dialect.Dialect
}

func NewGameRepository(db *sqlx.DB, d dialect.Dialect) *gameRepoImpl {
	return &gameRepoImpl{db: db, dialect: d}
}

func (r *gameRepoImpl) Create(ctx context.Context, g *entity.Game) error {
	genreJSON, _ := json.Marshal(g.Genre)
	tagsJSON, _ := json.Marshal(g.PlatformTags)
	screenshotsJSON, _ := json.Marshal(g.Screenshots)
	settingsJSON, _ := json.Marshal(g.Settings)

	var createdBy any
	if g.CreatedBy != uuid.Nil {
		createdBy = g.CreatedBy.String()
	}
	_, err := r.db.ExecContext(ctx, r.dialect.InsertGame(),
		g.ID.String(), g.TenantID.String(), g.Title, g.Slug, g.Description,
		string(genreJSON), string(tagsJSON), string(g.Status),
		g.ThumbnailURL, string(screenshotsJSON), string(settingsJSON),
		createdBy, g.CreatedAt, g.UpdatedAt,
	)
	return err
}

func (r *gameRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Game, error) {
	var row gameRow
	if err := r.db.GetContext(ctx, &row, r.dialect.SelectGameByID(), tenantID.String(), id.String()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrGameNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *gameRepoImpl) GetBySlug(ctx context.Context, tenantID uuid.UUID, slug string) (*entity.Game, error) {
	var row gameRow
	if err := r.db.GetContext(ctx, &row, r.dialect.SelectGameBySlug(), tenantID.String(), slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrGameNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *gameRepoImpl) List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Game], error) {
	var count int
	if err := r.db.GetContext(ctx, &count, r.dialect.SelectGamesCountByTenant(), tenantID.String()); err != nil {
		return nil, err
	}

	var rows []gameRow
	if err := r.db.SelectContext(ctx, &rows, r.dialect.SelectGamesByTenant(),
		tenantID.String(), page.Limit, page.Offset); err != nil {
		return nil, err
	}

	games := make([]entity.Game, 0, len(rows))
	for i := range rows {
		g, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		games = append(games, *g)
	}
	return &pagination.Result[entity.Game]{Items: games, Total: count}, nil
}

func (r *gameRepoImpl) Update(ctx context.Context, g *entity.Game) error {
	genreJSON, _ := json.Marshal(g.Genre)
	tagsJSON, _ := json.Marshal(g.PlatformTags)
	screenshotsJSON, _ := json.Marshal(g.Screenshots)
	settingsJSON, _ := json.Marshal(g.Settings)

	_, err := r.db.ExecContext(ctx, r.dialect.UpdateGame(),
		g.Title, g.Slug, g.Description,
		string(genreJSON), string(tagsJSON), string(g.Status),
		g.ThumbnailURL, string(screenshotsJSON), string(settingsJSON),
		g.UpdatedAt, g.TenantID.String(), g.ID.String(),
	)
	return err
}

func (r *gameRepoImpl) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, r.dialect.DeleteGame(), tenantID.String(), id.String())
	return err
}

func (r *gameRepoImpl) SetActiveBuild(ctx context.Context, tenantID, gameID, buildID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, r.dialect.SetGameActiveBuild(),
		buildID.String(), time.Now().UTC(), tenantID.String(), gameID.String(),
	)
	return err
}

func (r *gameRepoImpl) CreateBuild(ctx context.Context, b *entity.GameBuild) error {
	_, err := r.db.ExecContext(ctx, r.dialect.InsertGameBuild(),
		b.ID.String(), b.GameID.String(), b.Version, b.BuildURL,
		b.SizeBytes, b.Checksum, b.EntryPoint, string(b.Status), b.UploadedAt,
	)
	return err
}

func (r *gameRepoImpl) GetBuild(ctx context.Context, gameID, buildID uuid.UUID) (*entity.GameBuild, error) {
	var row buildRow
	if err := r.db.GetContext(ctx, &row, r.dialect.SelectGameBuildByID(), gameID.String(), buildID.String()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrBuildNotFound
		}
		return nil, err
	}
	return row.toEntity()
}

func (r *gameRepoImpl) ListBuilds(ctx context.Context, gameID uuid.UUID) ([]*entity.GameBuild, error) {
	var rows []buildRow
	if err := r.db.SelectContext(ctx, &rows, r.dialect.SelectGameBuildsByGame(), gameID.String()); err != nil {
		return nil, err
	}
	builds := make([]*entity.GameBuild, 0, len(rows))
	for i := range rows {
		b, err := rows[i].toEntity()
		if err != nil {
			return nil, err
		}
		builds = append(builds, b)
	}
	return builds, nil
}

func (r *gameRepoImpl) UpdateBuildStatus(ctx context.Context, buildID uuid.UUID, status entity.BuildStatus) error {
	_, err := r.db.ExecContext(ctx, r.dialect.UpdateGameBuildStatus(), string(status), buildID.String())
	return err
}