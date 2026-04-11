package jam

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CreateInput struct {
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
	CreatedBy       uuid.UUID  `json:"created_by"`
}

type CreateOutput struct {
	Jam *entity.Jam `json:"jam"`
}

type CreateUseCase struct {
	jamRepo  repository.JamRepository
	eventBus portservice.EventBus
}

func NewCreateUseCase(jamRepo repository.JamRepository, eventBus portservice.EventBus) *CreateUseCase {
	return &CreateUseCase{jamRepo: jamRepo, eventBus: eventBus}
}

func (uc *CreateUseCase) Execute(ctx context.Context, input CreateInput) (*CreateOutput, error) {
	tenantID := tenant.FromContext(ctx)

	now := time.Now()
	slug := generateSlug(input.Name)

	jam := &entity.Jam{
		ID:              uuid.New(),
		TenantID:        tenantID,
		Name:            input.Name,
		Slug:            slug,
		Theme:           input.Theme,
		Description:     input.Description,
		Rules:           input.Rules,
		Status:          entity.JamStatusDraft,
		SubmissionStart: input.SubmissionStart,
		SubmissionEnd:   input.SubmissionEnd,
		VotingStart:     input.VotingStart,
		VotingEnd:       input.VotingEnd,
		MaxSubmissions:  input.MaxSubmissions,
		CreatedBy:       input.CreatedBy,
		StartAt:         input.StartAt,
		EndAt:           input.EndAt,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := uc.jamRepo.Create(ctx, jam); err != nil {
		return nil, fmt.Errorf("create jam: %w", err)
	}

	_ = uc.eventBus.Publish(ctx, "jam.created", jam)

	return &CreateOutput{Jam: jam}, nil
}

func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove non-alphanumeric characters except hyphens
	var b strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
