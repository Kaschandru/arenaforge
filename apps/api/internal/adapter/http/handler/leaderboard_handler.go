package handler

import (
	"github.com/gofiber/fiber/v2"

	ucleaderboard "github.com/arenaforge/arenaforge/apps/api/internal/usecase/leaderboard"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

type LeaderboardHandler struct {
	gameLeaderboard       *ucleaderboard.GetGameLeaderboardUseCase
	tournamentLeaderboard *ucleaderboard.GetTournamentLeaderboardUseCase
	myRank                *ucleaderboard.GetMyRankUseCase
}

func NewLeaderboardHandler(
	gameLeaderboard *ucleaderboard.GetGameLeaderboardUseCase,
	tournamentLeaderboard *ucleaderboard.GetTournamentLeaderboardUseCase,
	myRank *ucleaderboard.GetMyRankUseCase,
) *LeaderboardHandler {
	return &LeaderboardHandler{
		gameLeaderboard:       gameLeaderboard,
		tournamentLeaderboard: tournamentLeaderboard,
		myRank:                myRank,
	}
}

// GET /api/v1/leaderboards/game/:gameId
func (h *LeaderboardHandler) GameLeaderboard(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("gameId"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}

	limit := c.QueryInt("limit", 50)

	entries, err := h.gameLeaderboard.Execute(c.UserContext(), gameID, limit)
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(entries)
}

// GET /api/v1/tournaments/:id/leaderboard
func (h *LeaderboardHandler) TournamentLeaderboard(c *fiber.Ctx) error {
	// Tournament leaderboard uses the tournament's game_id
	// The caller provides the game_id as a query param for now
	gameIDStr := c.Query("game_id")
	if gameIDStr == "" {
		return apierror.BadRequest("game_id query parameter is required")
	}

	gameID, err := parseUUID(gameIDStr)
	if err != nil {
		return apierror.BadRequest("invalid game_id")
	}

	limit := c.QueryInt("limit", 50)

	entries, err := h.tournamentLeaderboard.Execute(c.UserContext(), ucleaderboard.GetTournamentLeaderboardInput{
		GameID: gameID,
		Limit:  limit,
	})
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(entries)
}

// GET /api/v1/leaderboards/game/:gameId/me
func (h *LeaderboardHandler) MyGameRank(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("gameId"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	entry, err := h.myRank.Execute(c.UserContext(), gameID, playerID)
	if err != nil {
		return apierror.Internal()
	}
	if entry == nil {
		return apierror.NotFound("leaderboard entry")
	}
	return c.JSON(entry)
}

// GET /api/v1/tournaments/:id/leaderboard/me
func (h *LeaderboardHandler) MyTournamentRank(c *fiber.Ctx) error {
	gameIDStr := c.Query("game_id")
	if gameIDStr == "" {
		return apierror.BadRequest("game_id query parameter is required")
	}

	gameID, err := parseUUID(gameIDStr)
	if err != nil {
		return apierror.BadRequest("invalid game_id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	entry, err := h.myRank.Execute(c.UserContext(), gameID, playerID)
	if err != nil {
		return apierror.Internal()
	}
	if entry == nil {
		return apierror.NotFound("leaderboard entry")
	}
	return c.JSON(entry)
}
