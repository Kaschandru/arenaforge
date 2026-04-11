package jam

import (
	"context"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type VoteInput struct {
	SubmissionID uuid.UUID `json:"submission_id"`
	VoterID      uuid.UUID `json:"voter_id"`
	Overall      int       `json:"overall"`
	Fun          *int      `json:"fun"`
	Creativity   *int      `json:"creativity"`
	Technical    *int      `json:"technical"`
	ThemeFit     *int      `json:"theme_fit"`
	Comment      string    `json:"comment"`
}

type VoteOutput struct {
	Vote *entity.JamVote `json:"vote"`
}

type VoteUseCase struct {
	jamRepo repository.JamRepository
}

func NewVoteUseCase(jamRepo repository.JamRepository) *VoteUseCase {
	return &VoteUseCase{jamRepo: jamRepo}
}

func (uc *VoteUseCase) Execute(ctx context.Context, input VoteInput) (*VoteOutput, error) {
	tenantID := tenant.FromContext(ctx)

	// Verify submission exists
	sub, err := uc.jamRepo.GetSubmission(ctx, input.SubmissionID)
	if err != nil {
		return nil, fmt.Errorf("get submission: %w", err)
	}
	if sub == nil {
		return nil, entity.ErrSubmissionNotFound
	}

	// Verify jam is in voting state
	jam, err := uc.jamRepo.GetByID(ctx, tenantID, sub.JamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}
	if jam.Status != entity.JamStatusVotingOpen {
		return nil, ErrInvalidJamTransition
	}

	// Check if voter already voted on this submission
	existing, err := uc.jamRepo.GetVoteByVoterAndSubmission(ctx, input.SubmissionID, input.VoterID)
	if err != nil {
		return nil, fmt.Errorf("check existing vote: %w", err)
	}
	if existing != nil {
		return nil, entity.ErrAlreadyVoted
	}

	now := time.Now()
	vote := &entity.JamVote{
		ID:           uuid.New(),
		SubmissionID: input.SubmissionID,
		VoterID:      input.VoterID,
		Overall:      input.Overall,
		Fun:          input.Fun,
		Creativity:   input.Creativity,
		Technical:    input.Technical,
		ThemeFit:     input.ThemeFit,
		Comment:      input.Comment,
		VotedAt:      now,
	}

	if err := uc.jamRepo.CreateVote(ctx, vote); err != nil {
		return nil, fmt.Errorf("create vote: %w", err)
	}

	return &VoteOutput{Vote: vote}, nil
}
