package player

import (
	"context"

	"github.com/google/uuid"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	portrepo "github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
)

type GetTournamentsOutput struct {
	Tournaments []*entity.Tournament
}

type GetTournamentsUseCase struct {
	players     portrepo.PlayerRepository
	tournaments portrepo.TournamentRepository
}

func NewGetTournamentsUseCase(
	players portrepo.PlayerRepository,
	tournaments portrepo.TournamentRepository,
) *GetTournamentsUseCase {
	return &GetTournamentsUseCase{
		players:     players,
		tournaments: tournaments,
	}
}

func (uc *GetTournamentsUseCase) Execute(ctx context.Context, playerID uuid.UUID) (GetTournamentsOutput, error) {
	tenantID, ok := tenant.FromContextSafe(ctx)
	if !ok {
		return GetTournamentsOutput{}, entity.ErrUnauthorized
	}

	// Verify the player exists
	_, err := uc.players.GetByID(ctx, tenantID, playerID)
	if err != nil {
		return GetTournamentsOutput{}, err
	}

	// List tournaments for the tenant. Filtering by player registration
	// can be enhanced with a dedicated repo method later.
	result, err := uc.tournaments.List(ctx, tenantID, portrepo.TournamentFilter{}, pagination.DefaultParams())
	if err != nil {
		return GetTournamentsOutput{}, err
	}

	out := make([]*entity.Tournament, len(result.Items))
	for i := range result.Items {
		out[i] = &result.Items[i]
	}

	return GetTournamentsOutput{Tournaments: out}, nil
}
