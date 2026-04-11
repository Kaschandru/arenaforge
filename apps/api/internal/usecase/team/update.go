package team

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type UpdateInput struct {
	TeamID     uuid.UUID
	Name       string
	LogoURL    string
	MaxMembers int
	CaptainID  uuid.UUID // the requesting player, must be captain
}

type UpdateUseCase struct {
	teams portrepo.TeamRepository
}

func NewUpdateUseCase(teams portrepo.TeamRepository) *UpdateUseCase {
	return &UpdateUseCase{teams: teams}
}

func (uc *UpdateUseCase) Execute(ctx context.Context, in UpdateInput) (*entity.Team, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return nil, entity.ErrUnauthorized
	}

	t, err := uc.teams.GetByID(ctx, tenantID, in.TeamID)
	if err != nil {
		return nil, err
	}

	// Only the captain can update the team
	if t.CaptainID != in.CaptainID {
		return nil, entity.ErrForbidden
	}

	if in.Name != "" {
		t.Name = in.Name
		t.Slug = slugify(in.Name)
	}
	if in.LogoURL != "" {
		t.LogoURL = in.LogoURL
	}
	if in.MaxMembers > 0 {
		t.MaxMembers = in.MaxMembers
	}
	t.UpdatedAt = time.Now().UTC()

	if err := uc.teams.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}
