package team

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
	Name       string
	LogoURL    string
	GameID     *uuid.UUID
	MaxMembers int
	CaptainID  uuid.UUID
}

type CreateOutput struct {
	Team *entity.Team
}

type CreateUseCase struct {
	teams   portrepo.TeamRepository
	players portrepo.PlayerRepository
}

func NewCreateUseCase(teams portrepo.TeamRepository, players portrepo.PlayerRepository) *CreateUseCase {
	return &CreateUseCase{teams: teams, players: players}
}

func (uc *CreateUseCase) Execute(ctx context.Context, in CreateInput) (CreateOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return CreateOutput{}, entity.ErrUnauthorized
	}

	// Verify the captain exists
	_, err := uc.players.GetByID(ctx, tenantID, in.CaptainID)
	if err != nil {
		return CreateOutput{}, err
	}

	if in.MaxMembers <= 0 {
		in.MaxMembers = 5
	}

	now := time.Now().UTC()
	t := &entity.Team{
		ID:         uuid.New(),
		TenantID:   tenantID,
		Name:       in.Name,
		Slug:       slugify(in.Name),
		LogoURL:    in.LogoURL,
		CaptainID:  in.CaptainID,
		GameID:     in.GameID,
		MaxMembers: in.MaxMembers,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := uc.teams.Create(ctx, t); err != nil {
		return CreateOutput{}, err
	}

	// Auto-add captain as a member with "captain" role
	member := &entity.TeamMember{
		TeamID:   t.ID,
		PlayerID: in.CaptainID,
		Role:     "captain",
		JoinedAt: now,
	}
	if err := uc.teams.AddMember(ctx, member); err != nil {
		return CreateOutput{}, err
	}

	return CreateOutput{Team: t}, nil
}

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
