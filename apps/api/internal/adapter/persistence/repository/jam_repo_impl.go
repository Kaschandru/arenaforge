package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

// jamDialect extends dialect.Dialect with jam-specific query methods.
// All three dialect implementations (SQLite, Postgres, MySQL) satisfy this interface.
type jamDialect interface {
	dialect.Dialect
	InsertJam() string
	SelectJamByID() string
	SelectJamsByTenant() string
	SelectJamsCountByTenant() string
	UpdateJam() string
	DeleteJam() string
	InsertJamSubmission() string
	SelectJamSubmission() string
	SelectJamSubmissions() string
	InsertJamVote() string
	SelectJamVoteByVoterAndSubmission() string
	SelectJamVotesBySubmission() string
	UpsertJamResult() string
	SelectJamResults() string
}

type jamRepoImpl struct {
	db      *sqlx.DB
	dialect jamDialect
}

func NewJamRepository(db *sqlx.DB, d jamDialect) *jamRepoImpl {
	return &jamRepoImpl{db: db, dialect: d}
}

func (r *jamRepoImpl) Create(ctx context.Context, jam *entity.Jam) error {
	query := r.dialect.InsertJam()
	_, err := r.db.ExecContext(ctx, query,
		jam.ID, jam.TenantID, jam.Name, jam.Slug, jam.Theme, jam.Description,
		jam.Rules, jam.Status, jam.SubmissionStart, jam.SubmissionEnd,
		jam.VotingStart, jam.VotingEnd, jam.MaxSubmissions, jam.CreatedBy,
		jam.StartAt, jam.EndAt, jam.CreatedAt, jam.UpdatedAt,
	)
	return err
}

func (r *jamRepoImpl) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Jam, error) {
	query := r.dialect.SelectJamByID()
	var jam entity.Jam
	err := r.db.GetContext(ctx, &jam, query, tenantID, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &jam, nil
}

func (r *jamRepoImpl) List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Jam], error) {
	// Count total
	countQuery := r.dialect.SelectJamsCountByTenant()
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, tenantID); err != nil {
		return nil, err
	}

	query := r.dialect.SelectJamsByTenant()
	var jams []entity.Jam
	if err := r.db.SelectContext(ctx, &jams, query, tenantID, page.Limit, page.Offset); err != nil {
		return nil, err
	}

	totalPages := total / page.Limit
	if total%page.Limit > 0 {
		totalPages++
	}

	return &pagination.Result[entity.Jam]{
		Items:      jams,
		Total:      total,
		Page:       page.Page,
		Limit:      page.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *jamRepoImpl) Update(ctx context.Context, jam *entity.Jam) error {
	query := r.dialect.UpdateJam()
	_, err := r.db.ExecContext(ctx, query,
		jam.Name, jam.Slug, jam.Theme, jam.Description, jam.Rules, jam.Status,
		jam.SubmissionStart, jam.SubmissionEnd, jam.VotingStart, jam.VotingEnd,
		jam.MaxSubmissions, jam.StartAt, jam.EndAt, jam.UpdatedAt,
		jam.TenantID, jam.ID,
	)
	return err
}

func (r *jamRepoImpl) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := r.dialect.DeleteJam()
	_, err := r.db.ExecContext(ctx, query, tenantID, id)
	return err
}

// ── Submissions ─────────────────────────────────────────────────────────────

func (r *jamRepoImpl) CreateSubmission(ctx context.Context, sub *entity.JamSubmission) error {
	query := r.dialect.InsertJamSubmission()
	_, err := r.db.ExecContext(ctx, query,
		sub.ID, sub.JamID, sub.GameID, sub.DeveloperID,
		sub.Title, sub.Description, sub.SubmittedAt,
	)
	return err
}

func (r *jamRepoImpl) GetSubmission(ctx context.Context, id uuid.UUID) (*entity.JamSubmission, error) {
	query := r.dialect.SelectJamSubmission()
	var sub entity.JamSubmission
	err := r.db.GetContext(ctx, &sub, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &sub, nil
}

func (r *jamRepoImpl) ListSubmissions(ctx context.Context, jamID uuid.UUID) ([]*entity.JamSubmission, error) {
	query := r.dialect.SelectJamSubmissions()
	var subs []*entity.JamSubmission
	if err := r.db.SelectContext(ctx, &subs, query, jamID); err != nil {
		return nil, err
	}
	return subs, nil
}

// ── Votes ───────────────────────────────────────────────────────────────────

func (r *jamRepoImpl) CreateVote(ctx context.Context, vote *entity.JamVote) error {
	query := r.dialect.InsertJamVote()
	_, err := r.db.ExecContext(ctx, query,
		vote.ID, vote.SubmissionID, vote.VoterID, vote.Overall,
		vote.Fun, vote.Creativity, vote.Technical, vote.ThemeFit,
		vote.Comment, vote.VotedAt,
	)
	return err
}

func (r *jamRepoImpl) GetVoteByVoterAndSubmission(ctx context.Context, submissionID, voterID uuid.UUID) (*entity.JamVote, error) {
	query := r.dialect.SelectJamVoteByVoterAndSubmission()
	var vote entity.JamVote
	err := r.db.GetContext(ctx, &vote, query, submissionID, voterID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &vote, nil
}

func (r *jamRepoImpl) ListVotesBySubmission(ctx context.Context, submissionID uuid.UUID) ([]*entity.JamVote, error) {
	query := r.dialect.SelectJamVotesBySubmission()
	var votes []*entity.JamVote
	if err := r.db.SelectContext(ctx, &votes, query, submissionID); err != nil {
		return nil, err
	}
	return votes, nil
}

// ── Results ─────────────────────────────────────────────────────────────────

func (r *jamRepoImpl) UpsertResult(ctx context.Context, result *entity.JamResult) error {
	query := r.dialect.UpsertJamResult()
	_, err := r.db.ExecContext(ctx, query,
		result.SubmissionID, result.Rank, result.BayesianScore,
		result.VoteCount, result.AvgOverall, result.AvgFun,
		result.AvgCreativity, result.AvgTechnical, result.AvgThemeFit,
	)
	return err
}

func (r *jamRepoImpl) ListResults(ctx context.Context, jamID uuid.UUID) ([]*entity.JamResult, error) {
	query := r.dialect.SelectJamResults()
	var results []*entity.JamResult
	if err := r.db.SelectContext(ctx, &results, query, jamID); err != nil {
		return nil, err
	}
	return results, nil
}
