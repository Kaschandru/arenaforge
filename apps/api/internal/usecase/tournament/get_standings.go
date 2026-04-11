package tournament

import (
	"context"
	"sort"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

// PlayerStanding represents a player's standings in a tournament.
type PlayerStanding struct {
	PlayerID uuid.UUID `json:"player_id"`
	Wins     int       `json:"wins"`
	Losses   int       `json:"losses"`
	Draws    int       `json:"draws"`
	Points   int       `json:"points"`
	Rank     int       `json:"rank"`
}

type GetStandingsOutput struct {
	Standings []PlayerStanding
}

type GetStandingsUseCase struct {
	tournamentRepo repository.TournamentRepository
	matchRepo      repository.MatchRepository
}

func NewGetStandingsUseCase(
	tournamentRepo repository.TournamentRepository,
	matchRepo repository.MatchRepository,
) *GetStandingsUseCase {
	return &GetStandingsUseCase{
		tournamentRepo: tournamentRepo,
		matchRepo:      matchRepo,
	}
}

func (uc *GetStandingsUseCase) Execute(ctx context.Context, tournamentID uuid.UUID) (*GetStandingsOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, tournamentID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	matches, err := uc.matchRepo.ListByTournament(ctx, tenantID, tournamentID)
	if err != nil {
		return nil, err
	}

	// Compute standings from completed matches
	stats := make(map[uuid.UUID]*PlayerStanding)

	ensurePlayer := func(id uuid.UUID) *PlayerStanding {
		if s, ok := stats[id]; ok {
			return s
		}
		s := &PlayerStanding{PlayerID: id}
		stats[id] = s
		return s
	}

	for _, m := range matches {
		if m.Status != entity.MatchStatusCompleted && m.Status != entity.MatchStatusBye {
			continue
		}

		if m.Player1ID != nil {
			ensurePlayer(*m.Player1ID)
		}
		if m.Player2ID != nil {
			ensurePlayer(*m.Player2ID)
		}

		if m.WinnerID != nil {
			winner := ensurePlayer(*m.WinnerID)
			winner.Wins++
			winner.Points += 3

			// Mark loser
			if m.Player1ID != nil && m.Player2ID != nil {
				var loserID uuid.UUID
				if *m.WinnerID == *m.Player1ID {
					loserID = *m.Player2ID
				} else {
					loserID = *m.Player1ID
				}
				loser := ensurePlayer(loserID)
				loser.Losses++
			}
		}
	}

	// Convert to sorted slice
	standings := make([]PlayerStanding, 0, len(stats))
	for _, s := range stats {
		standings = append(standings, *s)
	}

	sort.Slice(standings, func(i, j int) bool {
		if standings[i].Points != standings[j].Points {
			return standings[i].Points > standings[j].Points
		}
		return standings[i].Wins > standings[j].Wins
	})

	// Assign ranks
	for i := range standings {
		standings[i].Rank = i + 1
	}

	return &GetStandingsOutput{Standings: standings}, nil
}
