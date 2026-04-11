package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	"github.com/arenaforge/arenaforge/apps/api/internal/port/repository"
	uctournament "github.com/arenaforge/arenaforge/apps/api/internal/usecase/tournament"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type TournamentHandler struct {
	createUC        *uctournament.CreateUseCase
	listUC          *uctournament.ListUseCase
	getUC           *uctournament.GetUseCase
	updateUC        *uctournament.UpdateUseCase
	deleteUC        *uctournament.DeleteUseCase
	publishUC       *uctournament.PublishUseCase
	startUC         *uctournament.StartUseCase
	cancelUC        *uctournament.CancelUseCase
	registerUC      *uctournament.RegisterUseCase
	withdrawUC      *uctournament.WithdrawUseCase
	getBracketUC    *uctournament.GetBracketUseCase
	submitScoreUC   *uctournament.SubmitScoreUseCase
	overrideMatchUC *uctournament.OverrideMatchUseCase
	getStandingsUC  *uctournament.GetStandingsUseCase
}

func NewTournamentHandler(
	createUC *uctournament.CreateUseCase,
	listUC *uctournament.ListUseCase,
	getUC *uctournament.GetUseCase,
	updateUC *uctournament.UpdateUseCase,
	deleteUC *uctournament.DeleteUseCase,
	publishUC *uctournament.PublishUseCase,
	startUC *uctournament.StartUseCase,
	cancelUC *uctournament.CancelUseCase,
	registerUC *uctournament.RegisterUseCase,
	withdrawUC *uctournament.WithdrawUseCase,
	getBracketUC *uctournament.GetBracketUseCase,
	submitScoreUC *uctournament.SubmitScoreUseCase,
	overrideMatchUC *uctournament.OverrideMatchUseCase,
	getStandingsUC *uctournament.GetStandingsUseCase,
) *TournamentHandler {
	return &TournamentHandler{
		createUC:        createUC,
		listUC:          listUC,
		getUC:           getUC,
		updateUC:        updateUC,
		deleteUC:        deleteUC,
		publishUC:       publishUC,
		startUC:         startUC,
		cancelUC:        cancelUC,
		registerUC:      registerUC,
		withdrawUC:      withdrawUC,
		getBracketUC:    getBracketUC,
		submitScoreUC:   submitScoreUC,
		overrideMatchUC: overrideMatchUC,
		getStandingsUC:  getStandingsUC,
	}
}

// POST /api/v1/tournaments
func (h *TournamentHandler) Create(c *fiber.Ctx) error {
	var input uctournament.CreateInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	output, err := h.createUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		return apierror.Internal()
	}

	return c.Status(fiber.StatusCreated).JSON(output.Tournament)
}

// GET /api/v1/tournaments
func (h *TournamentHandler) List(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}
	params := pagination.Params{Limit: limit, Offset: (page - 1) * limit, Page: page}

	filter := repository.TournamentFilter{}

	out, err := h.listUC.Execute(c.UserContext(), filter, params)
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(out.Result)
}

// GET /api/v1/tournaments/:id
func (h *TournamentHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.getUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.JSON(out.Tournament)
}

// PUT /api/v1/tournaments/:id
func (h *TournamentHandler) Update(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		BracketType string `json:"bracket_type"`
		MaxPlayers  int    `json:"max_players"`
		EntryFee    int64  `json:"entry_fee"`
		PrizePool   int64  `json:"prize_pool"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	out, err := h.updateUC.Execute(c.UserContext(), uctournament.UpdateInput{
		ID:          id,
		Name:        body.Name,
		Description: body.Description,
		BracketType: entity.BracketType(body.BracketType),
		MaxPlayers:  body.MaxPlayers,
		EntryFee:    body.EntryFee,
		PrizePool:   body.PrizePool,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.JSON(out.Tournament)
}

// DELETE /api/v1/tournaments/:id
func (h *TournamentHandler) Delete(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	if err := h.deleteUC.Execute(c.UserContext(), id); err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// POST /api/v1/tournaments/:id/publish
func (h *TournamentHandler) Publish(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.publishUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(out.Tournament)
}

// POST /api/v1/tournaments/:id/start
func (h *TournamentHandler) Start(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.startUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		if errors.Is(err, entity.ErrTournamentNotOpen) {
			return apierror.BadRequest(err.Error())
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(fiber.Map{
		"tournament": out.Tournament,
		"matches":    out.Matches,
	})
}

// POST /api/v1/tournaments/:id/cancel
func (h *TournamentHandler) Cancel(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.cancelUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(out.Tournament)
}

// POST /api/v1/tournaments/:id/register
func (h *TournamentHandler) Register(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("player_id not found in token")
	}

	out, err := h.registerUC.Execute(c.UserContext(), uctournament.RegisterInput{
		TournamentID: id,
		PlayerID:     playerID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		if errors.Is(err, entity.ErrTournamentNotOpen) {
			return apierror.BadRequest("tournament is not open for registration")
		}
		if errors.Is(err, entity.ErrPlayerAlreadyRegistered) {
			return apierror.Conflict("already registered for this tournament")
		}
		if errors.Is(err, entity.ErrTournamentFull) {
			return apierror.BadRequest("tournament is full")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Registration)
}

// DELETE /api/v1/tournaments/:id/register
func (h *TournamentHandler) Withdraw(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("player_id not found in token")
	}

	err = h.withdrawUC.Execute(c.UserContext(), uctournament.WithdrawInput{
		TournamentID: id,
		PlayerID:     playerID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		if errors.Is(err, entity.ErrTournamentNotOpen) {
			return apierror.BadRequest("tournament is not open for registration")
		}
		if errors.Is(err, entity.ErrRegistrationNotFound) {
			return apierror.NotFound("registration")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// GET /api/v1/tournaments/:id/bracket
func (h *TournamentHandler) GetBracket(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.getBracketUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{
		"tournament": out.Tournament,
		"matches":    out.Matches,
	})
}

// GET /api/v1/tournaments/:id/matches
func (h *TournamentHandler) GetMatches(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.getBracketUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"matches": out.Matches})
}

// GET /api/v1/tournaments/:id/matches/:matchId
func (h *TournamentHandler) GetMatch(c *fiber.Ctx) error {
	_, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	matchID, err := parseUUID(c.Params("matchId"))
	if err != nil {
		return apierror.BadRequest("invalid match id")
	}

	// Reuse bracket UC to get the match — we verify tournament ownership
	tournamentID, _ := parseUUID(c.Params("id"))
	out, err := h.getBracketUC.Execute(c.UserContext(), tournamentID)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}

	for _, m := range out.Matches {
		if m.ID == matchID {
			return c.JSON(m)
		}
	}
	return apierror.NotFound("match")
}

// POST /api/v1/tournaments/:id/matches/:matchId/score
func (h *TournamentHandler) SubmitScore(c *fiber.Ctx) error {
	tournamentID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}
	matchID, err := parseUUID(c.Params("matchId"))
	if err != nil {
		return apierror.BadRequest("invalid match id")
	}

	var body struct {
		Score1 int `json:"score1"`
		Score2 int `json:"score2"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	out, err := h.submitScoreUC.Execute(c.UserContext(), uctournament.SubmitScoreInput{
		TournamentID: tournamentID,
		MatchID:      matchID,
		Score1:       body.Score1,
		Score2:       body.Score2,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		if errors.Is(err, entity.ErrTournamentNotInProgress) {
			return apierror.BadRequest("tournament is not in progress")
		}
		if errors.Is(err, entity.ErrMatchNotFound) {
			return apierror.NotFound("match")
		}
		if errors.Is(err, entity.ErrMatchAlreadyCompleted) {
			return apierror.Conflict("match is already completed")
		}
		if errors.Is(err, entity.ErrInvalidScore) {
			return apierror.BadRequest("invalid score: scores must be non-negative and not equal")
		}
		return apierror.Internal()
	}
	return c.JSON(out.Match)
}

// PUT /api/v1/tournaments/:id/matches/:matchId/override
func (h *TournamentHandler) OverrideMatch(c *fiber.Ctx) error {
	tournamentID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}
	matchID, err := parseUUID(c.Params("matchId"))
	if err != nil {
		return apierror.BadRequest("invalid match id")
	}

	var body struct {
		WinnerID string `json:"winner_id"`
		Score1   int    `json:"score1"`
		Score2   int    `json:"score2"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	winnerID, err := parseUUID(body.WinnerID)
	if err != nil {
		return apierror.BadRequest("invalid winner_id")
	}

	out, err := h.overrideMatchUC.Execute(c.UserContext(), uctournament.OverrideMatchInput{
		TournamentID: tournamentID,
		MatchID:      matchID,
		WinnerID:     winnerID,
		Score1:       body.Score1,
		Score2:       body.Score2,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		if errors.Is(err, entity.ErrMatchNotFound) {
			return apierror.NotFound("match")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(out.Match)
}

// GET /api/v1/tournaments/:id/standings
func (h *TournamentHandler) GetStandings(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid tournament id")
	}

	out, err := h.getStandingsUC.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTournamentNotFound) {
			return apierror.NotFound("tournament")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"standings": out.Standings})
}
