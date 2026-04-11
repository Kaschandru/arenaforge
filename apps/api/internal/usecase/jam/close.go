package jam

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	portservice "github.com/arenaforge/arenaforge/apps/api/internal/port/service"
	"github.com/arenaforge/arenaforge/apps/api/pkg/tenant"
	"github.com/google/uuid"
)

type CloseOutput struct {
	Jam     *entity.Jam        `json:"jam"`
	Results []*entity.JamResult `json:"results"`
}

type CloseUseCase struct {
	jamRepo  repository.JamRepository
	eventBus portservice.EventBus
}

func NewCloseUseCase(jamRepo repository.JamRepository, eventBus portservice.EventBus) *CloseUseCase {
	return &CloseUseCase{jamRepo: jamRepo, eventBus: eventBus}
}

func (uc *CloseUseCase) Execute(ctx context.Context, jamID uuid.UUID) (*CloseOutput, error) {
	tenantID := tenant.FromContext(ctx)

	jam, err := uc.jamRepo.GetByID(ctx, tenantID, jamID)
	if err != nil {
		return nil, fmt.Errorf("get jam: %w", err)
	}
	if jam == nil {
		return nil, entity.ErrJamNotFound
	}

	if jam.Status != entity.JamStatusVotingOpen {
		return nil, ErrInvalidJamTransition
	}

	// Fetch all submissions
	submissions, err := uc.jamRepo.ListSubmissions(ctx, jamID)
	if err != nil {
		return nil, fmt.Errorf("list submissions: %w", err)
	}

	// Fetch all votes per submission
	allVotes := make(map[uuid.UUID][]*entity.JamVote)
	for _, sub := range submissions {
		votes, err := uc.jamRepo.ListVotesBySubmission(ctx, sub.ID)
		if err != nil {
			return nil, fmt.Errorf("list votes for submission %s: %w", sub.ID, err)
		}
		allVotes[sub.ID] = votes
	}

	// Calculate Bayesian scores
	results := calculateBayesianScores(submissions, allVotes)

	// Persist results
	for _, r := range results {
		if err := uc.jamRepo.UpsertResult(ctx, r); err != nil {
			return nil, fmt.Errorf("upsert result for submission %s: %w", r.SubmissionID, err)
		}
	}

	// Update jam status
	jam.Status = entity.JamStatusCompleted
	jam.UpdatedAt = time.Now()
	if err := uc.jamRepo.Update(ctx, jam); err != nil {
		return nil, fmt.Errorf("update jam status: %w", err)
	}

	_ = uc.eventBus.Publish(ctx, "jam.completed", jam)

	return &CloseOutput{Jam: jam, Results: results}, nil
}

func calculateBayesianScores(submissions []*entity.JamSubmission, allVotes map[uuid.UUID][]*entity.JamVote) []*entity.JamResult {
	const C = 10.0 // confidence threshold

	// Calculate global mean
	totalScore := 0.0
	totalVotes := 0
	for _, votes := range allVotes {
		for _, v := range votes {
			totalScore += float64(v.Overall)
			totalVotes++
		}
	}
	m := 3.0 // default mean
	if totalVotes > 0 {
		m = totalScore / float64(totalVotes)
	}

	var results []*entity.JamResult
	for _, sub := range submissions {
		votes := allVotes[sub.ID]
		voteCount := len(votes)

		sumOverall, sumFun, sumCreativity, sumTechnical, sumThemeFit := 0.0, 0.0, 0.0, 0.0, 0.0
		funCount, creativityCount, technicalCount, themeFitCount := 0, 0, 0, 0

		for _, v := range votes {
			sumOverall += float64(v.Overall)
			if v.Fun != nil {
				sumFun += float64(*v.Fun)
				funCount++
			}
			if v.Creativity != nil {
				sumCreativity += float64(*v.Creativity)
				creativityCount++
			}
			if v.Technical != nil {
				sumTechnical += float64(*v.Technical)
				technicalCount++
			}
			if v.ThemeFit != nil {
				sumThemeFit += float64(*v.ThemeFit)
				themeFitCount++
			}
		}

		bayesian := (C*m + sumOverall) / (C + float64(voteCount))

		result := &entity.JamResult{
			SubmissionID:  sub.ID,
			BayesianScore: bayesian,
			VoteCount:     voteCount,
		}
		if voteCount > 0 {
			result.AvgOverall = sumOverall / float64(voteCount)
		}
		if funCount > 0 {
			result.AvgFun = sumFun / float64(funCount)
		}
		if creativityCount > 0 {
			result.AvgCreativity = sumCreativity / float64(creativityCount)
		}
		if technicalCount > 0 {
			result.AvgTechnical = sumTechnical / float64(technicalCount)
		}
		if themeFitCount > 0 {
			result.AvgThemeFit = sumThemeFit / float64(themeFitCount)
		}

		results = append(results, result)
	}

	// Sort by bayesian_score DESC, assign ranks
	sort.Slice(results, func(i, j int) bool {
		return results[i].BayesianScore > results[j].BayesianScore
	})
	for i := range results {
		results[i].Rank = i + 1
	}

	return results
}
