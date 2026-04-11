package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucjam "github.com/arenaforge/arenaforge/apps/api/internal/usecase/jam"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type JamHandler struct {
	create             *ucjam.CreateUseCase
	list               *ucjam.ListUseCase
	get                *ucjam.GetUseCase
	update             *ucjam.UpdateUseCase
	openSubmissions    *ucjam.OpenSubmissionsUseCase
	openVoting         *ucjam.OpenVotingUseCase
	close              *ucjam.CloseUseCase
	cancel             *ucjam.CancelUseCase
	submit             *ucjam.SubmitUseCase
	listSubmissions    *ucjam.ListSubmissionsUseCase
	vote               *ucjam.VoteUseCase
	getResults         *ucjam.GetResultsUseCase
	convertToTournament *ucjam.ConvertToTournamentUseCase
}

func NewJamHandler(
	create *ucjam.CreateUseCase,
	list *ucjam.ListUseCase,
	get *ucjam.GetUseCase,
	update *ucjam.UpdateUseCase,
	openSubmissions *ucjam.OpenSubmissionsUseCase,
	openVoting *ucjam.OpenVotingUseCase,
	closeUC *ucjam.CloseUseCase,
	cancel *ucjam.CancelUseCase,
	submit *ucjam.SubmitUseCase,
	listSubmissions *ucjam.ListSubmissionsUseCase,
	vote *ucjam.VoteUseCase,
	getResults *ucjam.GetResultsUseCase,
	convertToTournament *ucjam.ConvertToTournamentUseCase,
) *JamHandler {
	return &JamHandler{
		create:             create,
		list:               list,
		get:                get,
		update:             update,
		openSubmissions:    openSubmissions,
		openVoting:         openVoting,
		close:              closeUC,
		cancel:             cancel,
		submit:             submit,
		listSubmissions:    listSubmissions,
		vote:               vote,
		getResults:         getResults,
		convertToTournament: convertToTournament,
	}
}

// POST /api/v1/jams
func (h *JamHandler) Create(c *fiber.Ctx) error {
	var body struct {
		Name            string `json:"name"`
		Theme           string `json:"theme"`
		Description     string `json:"description"`
		Rules           string `json:"rules"`
		SubmissionStart string `json:"submission_start"`
		SubmissionEnd   string `json:"submission_end"`
		VotingStart     string `json:"voting_start"`
		VotingEnd       string `json:"voting_end"`
		MaxSubmissions  *int   `json:"max_submissions"`
		StartAt         string `json:"start_at"`
		EndAt           string `json:"end_at"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.Name == "" {
		return apierror.BadRequest("name is required")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, _ := parseUUID(playerIDStr)

	input := ucjam.CreateInput{
		Name:           body.Name,
		Theme:          body.Theme,
		Description:    body.Description,
		Rules:          body.Rules,
		MaxSubmissions: body.MaxSubmissions,
		CreatedBy:      playerID,
	}

	if body.SubmissionStart != "" {
		t, err := parseTime(body.SubmissionStart)
		if err != nil {
			return apierror.BadRequest("invalid submission_start format")
		}
		input.SubmissionStart = &t
	}
	if body.SubmissionEnd != "" {
		t, err := parseTime(body.SubmissionEnd)
		if err != nil {
			return apierror.BadRequest("invalid submission_end format")
		}
		input.SubmissionEnd = &t
	}
	if body.VotingStart != "" {
		t, err := parseTime(body.VotingStart)
		if err != nil {
			return apierror.BadRequest("invalid voting_start format")
		}
		input.VotingStart = &t
	}
	if body.VotingEnd != "" {
		t, err := parseTime(body.VotingEnd)
		if err != nil {
			return apierror.BadRequest("invalid voting_end format")
		}
		input.VotingEnd = &t
	}
	if body.StartAt != "" {
		t, err := parseTime(body.StartAt)
		if err != nil {
			return apierror.BadRequest("invalid start_at format")
		}
		input.StartAt = t
	}
	if body.EndAt != "" {
		t, err := parseTime(body.EndAt)
		if err != nil {
			return apierror.BadRequest("invalid end_at format")
		}
		input.EndAt = t
	}

	out, err := h.create.Execute(c.UserContext(), input)
	if err != nil {
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Jam)
}

// GET /api/v1/jams
func (h *JamHandler) List(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}
	params := pagination.Params{Limit: limit, Offset: (page - 1) * limit, Page: page}

	out, err := h.list.Execute(c.UserContext(), params)
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(out.Result)
}

// GET /api/v1/jams/:id
func (h *JamHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	jam, err := h.get.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		return apierror.Internal()
	}
	return c.JSON(jam)
}

// PUT /api/v1/jams/:id
func (h *JamHandler) Update(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	var body struct {
		Name            string `json:"name"`
		Theme           string `json:"theme"`
		Description     string `json:"description"`
		Rules           string `json:"rules"`
		SubmissionStart string `json:"submission_start"`
		SubmissionEnd   string `json:"submission_end"`
		VotingStart     string `json:"voting_start"`
		VotingEnd       string `json:"voting_end"`
		MaxSubmissions  *int   `json:"max_submissions"`
		StartAt         string `json:"start_at"`
		EndAt           string `json:"end_at"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	input := ucjam.UpdateInput{
		ID:             id,
		Name:           body.Name,
		Theme:          body.Theme,
		Description:    body.Description,
		Rules:          body.Rules,
		MaxSubmissions: body.MaxSubmissions,
	}

	if body.SubmissionStart != "" {
		t, err := parseTime(body.SubmissionStart)
		if err != nil {
			return apierror.BadRequest("invalid submission_start format")
		}
		input.SubmissionStart = &t
	}
	if body.SubmissionEnd != "" {
		t, err := parseTime(body.SubmissionEnd)
		if err != nil {
			return apierror.BadRequest("invalid submission_end format")
		}
		input.SubmissionEnd = &t
	}
	if body.VotingStart != "" {
		t, err := parseTime(body.VotingStart)
		if err != nil {
			return apierror.BadRequest("invalid voting_start format")
		}
		input.VotingStart = &t
	}
	if body.VotingEnd != "" {
		t, err := parseTime(body.VotingEnd)
		if err != nil {
			return apierror.BadRequest("invalid voting_end format")
		}
		input.VotingEnd = &t
	}
	if body.StartAt != "" {
		t, err := parseTime(body.StartAt)
		if err != nil {
			return apierror.BadRequest("invalid start_at format")
		}
		input.StartAt = t
	}
	if body.EndAt != "" {
		t, err := parseTime(body.EndAt)
		if err != nil {
			return apierror.BadRequest("invalid end_at format")
		}
		input.EndAt = t
	}

	out, err := h.update.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		return apierror.Internal()
	}
	return c.JSON(out.Jam)
}

// POST /api/v1/jams/:id/open-submissions
func (h *JamHandler) OpenSubmissions(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	jam, err := h.openSubmissions.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, ucjam.ErrInvalidJamTransition) {
			return apierror.Conflict("jam must be in draft status to open submissions")
		}
		return apierror.Internal()
	}
	return c.JSON(jam)
}

// POST /api/v1/jams/:id/open-voting
func (h *JamHandler) OpenVoting(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	jam, err := h.openVoting.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, ucjam.ErrInvalidJamTransition) {
			return apierror.Conflict("jam must be in submissions_open status to open voting")
		}
		return apierror.Internal()
	}
	return c.JSON(jam)
}

// POST /api/v1/jams/:id/close
func (h *JamHandler) Close(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	out, err := h.close.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, ucjam.ErrInvalidJamTransition) {
			return apierror.Conflict("jam must be in voting_open status to close")
		}
		return apierror.Internal()
	}
	return c.JSON(out)
}

// POST /api/v1/jams/:id/cancel
func (h *JamHandler) Cancel(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	jam, err := h.cancel.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, ucjam.ErrInvalidJamTransition) {
			return apierror.Conflict("jam is already cancelled")
		}
		return apierror.Internal()
	}
	return c.JSON(jam)
}

// POST /api/v1/jams/:id/submissions
func (h *JamHandler) Submit(c *fiber.Ctx) error {
	jamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	var body struct {
		GameID      string `json:"game_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.Title == "" {
		return apierror.BadRequest("title is required")
	}
	gameID, err := parseUUID(body.GameID)
	if err != nil {
		return apierror.BadRequest("invalid game_id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, _ := parseUUID(playerIDStr)

	out, err := h.submit.Execute(c.UserContext(), ucjam.SubmitInput{
		JamID:       jamID,
		GameID:      gameID,
		DeveloperID: playerID,
		Title:       body.Title,
		Description: body.Description,
	})
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, ucjam.ErrJamNotAcceptingSubmissions) {
			return apierror.Conflict("jam is not accepting submissions")
		}
		if errors.Is(err, ucjam.ErrMaxSubmissionsReached) {
			return apierror.Conflict("maximum submissions reached")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Submission)
}

// GET /api/v1/jams/:id/submissions
func (h *JamHandler) ListSubmissions(c *fiber.Ctx) error {
	jamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	subs, err := h.listSubmissions.Execute(c.UserContext(), jamID)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"submissions": subs})
}

// GET /api/v1/jams/:id/submissions/:subId
func (h *JamHandler) GetSubmission(c *fiber.Ctx) error {
	subID, err := parseUUID(c.Params("subId"))
	if err != nil {
		return apierror.BadRequest("invalid submission id")
	}

	// We need to verify the jam exists and the submission belongs to it
	jamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}

	subs, err := h.listSubmissions.Execute(c.UserContext(), jamID)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		return apierror.Internal()
	}

	for _, sub := range subs {
		if sub.ID == subID {
			return c.JSON(sub)
		}
	}
	return apierror.NotFound("submission")
}

// POST /api/v1/jams/:id/submissions/:subId/vote
func (h *JamHandler) Vote(c *fiber.Ctx) error {
	subID, err := parseUUID(c.Params("subId"))
	if err != nil {
		return apierror.BadRequest("invalid submission id")
	}
	var body struct {
		Overall    int    `json:"overall"`
		Fun        *int   `json:"fun"`
		Creativity *int   `json:"creativity"`
		Technical  *int   `json:"technical"`
		ThemeFit   *int   `json:"theme_fit"`
		Comment    string `json:"comment"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.Overall < 1 || body.Overall > 5 {
		return apierror.BadRequest("overall must be between 1 and 5")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, _ := parseUUID(playerIDStr)

	out, err := h.vote.Execute(c.UserContext(), ucjam.VoteInput{
		SubmissionID: subID,
		VoterID:      playerID,
		Overall:      body.Overall,
		Fun:          body.Fun,
		Creativity:   body.Creativity,
		Technical:    body.Technical,
		ThemeFit:     body.ThemeFit,
		Comment:      body.Comment,
	})
	if err != nil {
		if errors.Is(err, entity.ErrSubmissionNotFound) {
			return apierror.NotFound("submission")
		}
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, entity.ErrAlreadyVoted) {
			return apierror.Conflict("already voted on this submission")
		}
		if errors.Is(err, ucjam.ErrInvalidJamTransition) {
			return apierror.Conflict("jam is not in voting phase")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Vote)
}

// GET /api/v1/jams/:id/results
func (h *JamHandler) GetResults(c *fiber.Ctx) error {
	jamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	results, err := h.getResults.Execute(c.UserContext(), jamID)
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"results": results})
}

// POST /api/v1/jams/:id/submissions/:subId/convert
func (h *JamHandler) ConvertToTournament(c *fiber.Ctx) error {
	jamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid jam id")
	}
	subID, err := parseUUID(c.Params("subId"))
	if err != nil {
		return apierror.BadRequest("invalid submission id")
	}

	out, err := h.convertToTournament.Execute(c.UserContext(), ucjam.ConvertToTournamentInput{
		JamID:        jamID,
		SubmissionID: subID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrJamNotFound) {
			return apierror.NotFound("jam")
		}
		if errors.Is(err, entity.ErrSubmissionNotFound) {
			return apierror.NotFound("submission")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Tournament)
}
