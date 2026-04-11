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

type UpdateInput struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Theme           string     `json:"theme"`
	Description     string     `json:"description"`
	Rules           string     `json:"rules"`
	SubmissionStart *time.Time `json:"submission_start"`
	SubmissionEnd   *time.Time `json:"submission_end"`
	VotingStart     *time.Time `json:"voting_start"`
	VotingEnd       *time.Time `json:"voting_end"`
	MaxSubmissions  *int       `json:"max_submissions"`
	StartAt         time.Time  `json:"start_at"`
	EndAt           time.Time  `json:"end_at"`
}

type UpdateOutput struct {
	Jam *entity.Jam `json:"jam"`
}

type UpdateUseCase struct {
	jamRepo repository.JamRepository
}

func NewUpdateUseCase(jamRepo repository.JamRepository) *UpdateUseCase {
	return &UpdateUseCase{jamRepo: jamRepo}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, input UpdateInput) (*UpdateOutput, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, input.ID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	if input.Name != "" {
		jam.Name = input.Name
		jam.Slug = generateSlug(input.Name)
	}
	if input.Theme != "" {
		jam.Theme = input.Theme
	}
	if input.Description != "" {
		jam.Description = input.Description
	}
	if input.Rules != "" {
		jam.Rules = input.Rules
	}
	if input.SubmissionStart != nil {
		jam.SubmissionStart = input.SubmissionStart
	}
	if input.SubmissionEnd != nil {
		jam.SubmissionEnd = input.SubmissionEnd
	}
	if input.VotingStart != nil {
		jam.VotingStart = input.VotingStart
	}
	if input.VotingEnd != nil {
		jam.VotingEnd = input.VotingEnd
	}
	if input.MaxSubmissions != nil {
		jam.MaxSubmissions = input.MaxSubmissions
	}
	if !input.StartAt.IsZero() {
		jam.StartAt = input.StartAt
	}
	if !input.EndAt.IsZero() {
		jam.EndAt = input.EndAt
	}
	jam.UpdatedAt = time.Now()

	if err := uc.jamRepo.Update(ctx, jam); err != nil {
		return nil, fmt.Errorf("update jam: %w", err)
	}

	return &UpdateOutput{Jam: jam}, nil
}
