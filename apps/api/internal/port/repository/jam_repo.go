package repository

import (
	"context"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/google/uuid"
)

type JamRepository interface {
	Create(ctx context.Context, jam *entity.Jam) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*entity.Jam, error)
	List(ctx context.Context, tenantID uuid.UUID, page pagination.Params) (*pagination.Result[entity.Jam], error)
	Update(ctx context.Context, jam *entity.Jam) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error

	// Submissions
	CreateSubmission(ctx context.Context, sub *entity.JamSubmission) error
	GetSubmission(ctx context.Context, id uuid.UUID) (*entity.JamSubmission, error)
	ListSubmissions(ctx context.Context, jamID uuid.UUID) ([]*entity.JamSubmission, error)

	// Votes
	CreateVote(ctx context.Context, vote *entity.JamVote) error
	GetVoteByVoterAndSubmission(ctx context.Context, submissionID, voterID uuid.UUID) (*entity.JamVote, error)
	ListVotesBySubmission(ctx context.Context, submissionID uuid.UUID) ([]*entity.JamVote, error)

	// Results
	UpsertResult(ctx context.Context, result *entity.JamResult) error
	ListResults(ctx context.Context, jamID uuid.UUID) ([]*entity.JamResult, error)
}
