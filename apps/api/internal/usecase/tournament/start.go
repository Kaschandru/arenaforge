package tournament

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type StartOutput struct {
	Tournament *entity.Tournament
	Matches    []*entity.Match
}

type StartUseCase struct {
	tournamentRepo    repository.TournamentRepository
	registrationRepo  repository.TournamentRegistrationRepository
	matchRepo         repository.MatchRepository
}

func NewStartUseCase(
	tournamentRepo repository.TournamentRepository,
	registrationRepo repository.TournamentRegistrationRepository,
	matchRepo repository.MatchRepository,
) *StartUseCase {
	return &StartUseCase{
		tournamentRepo:   tournamentRepo,
		registrationRepo: registrationRepo,
		matchRepo:        matchRepo,
	}
}

func (uc *StartUseCase) Execute(ctx context.Context, id uuid.UUID) (*StartOutput, error) {
	tenantID := tenant.FromContext(ctx)

	t, err := uc.tournamentRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, entity.ErrTournamentNotFound
	}

	if err := t.Start(); err != nil {
		return nil, err
	}

	// Get registered players
	registrations, err := uc.registrationRepo.ListByTournament(ctx, t.ID)
	if err != nil {
		return nil, fmt.Errorf("list registrations: %w", err)
	}
	if len(registrations) < 2 {
		return nil, fmt.Errorf("need at least 2 registered players to start")
	}

	// Shuffle for random seeding
	rand.Shuffle(len(registrations), func(i, j int) {
		registrations[i], registrations[j] = registrations[j], registrations[i]
	})

	// Generate bracket
	var matches []*entity.Match
	switch t.BracketType {
	case entity.BracketSingleElim:
		matches = generateSingleElimBracket(t.ID, tenantID, registrations)
	case entity.BracketRoundRobin:
		matches = generateRoundRobinMatches(t.ID, tenantID, registrations)
	default:
		matches = generateSingleElimBracket(t.ID, tenantID, registrations)
	}

	// Persist matches
	for _, m := range matches {
		if err := uc.matchRepo.Create(ctx, m); err != nil {
			return nil, fmt.Errorf("create match: %w", err)
		}
	}

	// Auto-advance byes in single elimination
	if t.BracketType == entity.BracketSingleElim {
		for _, m := range matches {
			if m.Status == entity.MatchStatusBye && m.WinnerID != nil && m.NextMatchID != nil {
				if err := advanceWinner(ctx, uc.matchRepo, tenantID, m); err != nil {
					return nil, fmt.Errorf("advance bye: %w", err)
				}
			}
		}
	}

	// Update tournament status
	if err := uc.tournamentRepo.Update(ctx, t); err != nil {
		return nil, err
	}

	return &StartOutput{Tournament: t, Matches: matches}, nil
}

func generateSingleElimBracket(tournamentID, tenantID uuid.UUID, players []*entity.TournamentRegistration) []*entity.Match {
	n := len(players)
	// Pad to next power of 2
	size := 1
	for size < n {
		size *= 2
	}
	// Number of rounds
	rounds := 0
	for s := size; s > 1; s /= 2 {
		rounds++
	}

	var matches []*entity.Match
	now := time.Now()

	// Create all matches for all rounds
	matchMap := make(map[string]*entity.Match) // "round-position" -> match

	for r := 1; r <= rounds; r++ {
		matchesInRound := size / (1 << r)
		for p := 1; p <= matchesInRound; p++ {
			m := &entity.Match{
				ID:           uuid.New(),
				TenantID:     tenantID,
				TournamentID: tournamentID,
				Round:        r,
				Position:     p,
				BracketSide:  "winners",
				Status:       entity.MatchStatusPending,
				Metadata:     map[string]any{},
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			matchMap[fmt.Sprintf("%d-%d", r, p)] = m
			matches = append(matches, m)
		}
	}

	// Link next_match_id
	for r := 1; r < rounds; r++ {
		matchesInRound := size / (1 << r)
		for p := 1; p <= matchesInRound; p++ {
			nextPos := (p + 1) / 2
			current := matchMap[fmt.Sprintf("%d-%d", r, p)]
			next := matchMap[fmt.Sprintf("%d-%d", r+1, nextPos)]
			if next != nil {
				current.NextMatchID = &next.ID
			}
		}
	}

	// Assign players to first round
	firstRoundMatches := size / 2
	for i := 0; i < firstRoundMatches; i++ {
		m := matchMap[fmt.Sprintf("1-%d", i+1)]
		p1Idx := i * 2
		p2Idx := i*2 + 1
		if p1Idx < n {
			pid := players[p1Idx].PlayerID
			m.Player1ID = &pid
		}
		if p2Idx < n {
			pid := players[p2Idx].PlayerID
			m.Player2ID = &pid
		}
		// If only one player, it's a bye
		if m.Player1ID != nil && m.Player2ID == nil {
			m.Status = entity.MatchStatusBye
			m.WinnerID = m.Player1ID
			now := time.Now()
			m.CompletedAt = &now
		}
	}

	return matches
}

func generateRoundRobinMatches(tournamentID, tenantID uuid.UUID, players []*entity.TournamentRegistration) []*entity.Match {
	n := len(players)
	var matches []*entity.Match
	now := time.Now()
	round := 1
	pos := 1
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			p1 := players[i].PlayerID
			p2 := players[j].PlayerID
			m := &entity.Match{
				ID:           uuid.New(),
				TenantID:     tenantID,
				TournamentID: tournamentID,
				Round:        round,
				Position:     pos,
				BracketSide:  "winners",
				Player1ID:    &p1,
				Player2ID:    &p2,
				Status:       entity.MatchStatusPending,
				Metadata:     map[string]any{},
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			matches = append(matches, m)
			pos++
		}
	}
	return matches
}

// advanceWinner places the winner of a completed match into the next match.
func advanceWinner(ctx context.Context, matchRepo repository.MatchRepository, tenantID uuid.UUID, completedMatch *entity.Match) error {
	if completedMatch.NextMatchID == nil || completedMatch.WinnerID == nil {
		return nil
	}

	nextMatch, err := matchRepo.GetByID(ctx, tenantID, *completedMatch.NextMatchID)
	if err != nil {
		return fmt.Errorf("get next match: %w", err)
	}
	if nextMatch == nil {
		return nil
	}

	// Place winner as Player1 or Player2 based on position
	if completedMatch.Position%2 == 1 {
		nextMatch.Player1ID = completedMatch.WinnerID
	} else {
		nextMatch.Player2ID = completedMatch.WinnerID
	}
	nextMatch.UpdatedAt = time.Now()

	return matchRepo.Update(ctx, nextMatch)
}
