package game

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type CreateInput struct {
	Title        string
	Description  string
	Genre        []string
	PlatformTags []string
	CreatedBy    uuid.UUID
}

type CreateOutput struct {
	Game *entity.Game
}

type CreateUseCase struct {
	games portrepo.GameRepository
}

func NewCreateUseCase(games portrepo.GameRepository) *CreateUseCase {
	return &CreateUseCase{games: games}
}

func (uc *CreateUseCase) Execute(ctx context.Context, in CreateInput) (CreateOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return CreateOutput{}, entity.ErrUnauthorized
	}

	slug := slugify(in.Title)
	if _, err := uc.games.GetBySlug(ctx, tenantID, slug); err == nil {
		return CreateOutput{}, entity.ErrGameSlugTaken
	}

	now := time.Now().UTC()
	g := &entity.Game{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Title:        in.Title,
		Slug:         slug,
		Description:  in.Description,
		Genre:        in.Genre,
		PlatformTags: in.PlatformTags,
		Status:       entity.GameStatusDraft,
		Screenshots:  []string{},
		Settings:     map[string]any{},
		CreatedBy:    in.CreatedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := uc.games.Create(ctx, g); err != nil {
		return CreateOutput{}, err
	}
	return CreateOutput{Game: g}, nil
}

// slugify converts a title into a URL-safe slug.
func slugify(title string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
