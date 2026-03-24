package game

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type UpdateInput struct {
	ID           uuid.UUID
	Title        string
	Description  string
	Genre        []string
	PlatformTags []string
	Status       entity.GameStatus
	ThumbnailURL string
	Screenshots  []string
	Settings     map[string]any
}

type UpdateUseCase struct {
	games portrepo.GameRepository
}

func NewUpdateUseCase(games portrepo.GameRepository) *UpdateUseCase {
	return &UpdateUseCase{games: games}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, in UpdateInput) (*entity.Game, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}

	g, err := uc.games.GetByID(ctx, tenantID, in.ID)
	if err != nil {
		return nil, err
	}

	newSlug := slugify(in.Title)
	if newSlug != g.Slug {
		if _, err := uc.games.GetBySlug(ctx, tenantID, newSlug); err == nil {
			return nil, entity.ErrGameSlugTaken
		} else if !errors.Is(err, entity.ErrGameNotFound) {
			return nil, err
		}
	}

	g.Title = in.Title
	g.Slug = newSlug
	g.Description = in.Description
	g.Genre = in.Genre
	g.PlatformTags = in.PlatformTags
	g.Status = in.Status
	g.ThumbnailURL = in.ThumbnailURL
	g.Screenshots = in.Screenshots
	g.Settings = in.Settings
	g.UpdatedAt = time.Now().UTC()

	if err := uc.games.Update(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}
