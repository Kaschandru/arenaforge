package jam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

var ErrJamNotAcceptingSubmissions = errors.New("jam is not accepting submissions")
var ErrMaxSubmissionsReached = errors.New("maximum submissions reached")

type SubmitInput struct {
	JamID       uuid.UUID `json:"jam_id"`
	GameID      uuid.UUID `json:"game_id"`
	DeveloperID uuid.UUID `json:"developer_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
}

type SubmitOutput struct {
	Submission *entity.JamSubmission `json:"submission"`
}

type SubmitUseCase struct {
	jamRepo repository.JamRepository
}

func NewSubmitUseCase(jamRepo repository.JamRepository) *SubmitUseCase {
	return &SubmitUseCase{jamRepo: jamRepo}
}

func (uc *SubmitUseCase) Execute(ctx context.Context, input SubmitInput) (*SubmitOutput, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, input.JamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	if jam.Status != entity.JamStatusSubmissionsOpen {
		return nil, ErrJamNotAcceptingSubmissions
	}

	// Check max submissions
	if jam.MaxSubmissions != nil {
		existing, err := uc.jamRepo.ListSubmissions(ctx, input.JamID)
		if err != nil {
			return nil, fmt.Errorf("list submissions: %w", err)
		}
		if len(existing) >= *jam.MaxSubmissions {
			return nil, ErrMaxSubmissionsReached
		}
	}

	now := time.Now()
	sub := &entity.JamSubmission{
		ID:          uuid.New(),
		JamID:       input.JamID,
		GameID:      input.GameID,
		DeveloperID: input.DeveloperID,
		Title:       input.Title,
		Description: input.Description,
		SubmittedAt: now,
	}

	if err := uc.jamRepo.CreateSubmission(ctx, sub); err != nil {
		return nil, fmt.Errorf("create submission: %w", err)
	}

	return &SubmitOutput{Submission: sub}, nil
}
