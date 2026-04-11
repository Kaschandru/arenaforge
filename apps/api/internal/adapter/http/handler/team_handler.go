package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucteam "github.com/arenaforge/arenaforge/apps/api/internal/usecase/team"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

type TeamHandler struct {
	create       *ucteam.CreateUseCase
	list         *ucteam.ListUseCase
	get          *ucteam.GetUseCase
	update       *ucteam.UpdateUseCase
	addMember    *ucteam.AddMemberUseCase
	removeMember *ucteam.RemoveMemberUseCase
}

func NewTeamHandler(
	create *ucteam.CreateUseCase,
	list *ucteam.ListUseCase,
	get *ucteam.GetUseCase,
	update *ucteam.UpdateUseCase,
	addMember *ucteam.AddMemberUseCase,
	removeMember *ucteam.RemoveMemberUseCase,
) *TeamHandler {
	return &TeamHandler{
		create:       create,
		list:         list,
		get:          get,
		update:       update,
		addMember:    addMember,
		removeMember: removeMember,
	}
}

// POST /api/v1/teams
func (h *TeamHandler) Create(c *fiber.Ctx) error {
	var body struct {
		Name       string `json:"name"`
		LogoURL    string `json:"logo_url"`
		GameID     string `json:"game_id"`
		MaxMembers int    `json:"max_members"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.Name == "" {
		return apierror.BadRequest("name is required")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	captainID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	in := ucteam.CreateInput{
		Name:       body.Name,
		LogoURL:    body.LogoURL,
		MaxMembers: body.MaxMembers,
		CaptainID:  captainID,
	}
	if body.GameID != "" {
		gid, err := parseUUID(body.GameID)
		if err != nil {
			return apierror.BadRequest("invalid game_id")
		}
		in.GameID = &gid
	}

	out, err := h.create.Execute(c.UserContext(), in)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Team)
}

// GET /api/v1/teams
func (h *TeamHandler) List(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	teams, err := h.list.Execute(c.UserContext(), limit, offset)
	if err != nil {
		return apierror.Internal()
	}
	return c.JSON(teams)
}

// GET /api/v1/teams/:id
func (h *TeamHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid team id")
	}

	out, err := h.get.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrTeamNotFound) {
			return apierror.NotFound("team")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{
		"team":    out.Team,
		"members": out.Members,
	})
}

// PUT /api/v1/teams/:id
func (h *TeamHandler) Update(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid team id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	captainID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	var body struct {
		Name       string `json:"name"`
		LogoURL    string `json:"logo_url"`
		MaxMembers int    `json:"max_members"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	t, err := h.update.Execute(c.UserContext(), ucteam.UpdateInput{
		TeamID:     id,
		Name:       body.Name,
		LogoURL:    body.LogoURL,
		MaxMembers: body.MaxMembers,
		CaptainID:  captainID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTeamNotFound) {
			return apierror.NotFound("team")
		}
		if errors.Is(err, entity.ErrForbidden) {
			return apierror.Forbidden("only the team captain can update the team")
		}
		return apierror.Internal()
	}
	return c.JSON(t)
}

// POST /api/v1/teams/:id/members
func (h *TeamHandler) AddMember(c *fiber.Ctx) error {
	teamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid team id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	captainID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	var body struct {
		PlayerID string `json:"player_id"`
		Role     string `json:"role"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.PlayerID == "" {
		return apierror.BadRequest("player_id is required")
	}

	memberID, err := parseUUID(body.PlayerID)
	if err != nil {
		return apierror.BadRequest("invalid player_id")
	}

	member, err := h.addMember.Execute(c.UserContext(), ucteam.AddMemberInput{
		TeamID:    teamID,
		PlayerID:  memberID,
		Role:      body.Role,
		CaptainID: captainID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTeamNotFound) {
			return apierror.NotFound("team")
		}
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		if errors.Is(err, entity.ErrForbidden) {
			return apierror.Forbidden("only the team captain can add members")
		}
		if errors.Is(err, entity.ErrTeamFull) {
			return apierror.BadRequest("team has reached maximum members")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(member)
}

// DELETE /api/v1/teams/:id/members/:playerId
func (h *TeamHandler) RemoveMember(c *fiber.Ctx) error {
	teamID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid team id")
	}

	memberID, err := parseUUID(c.Params("playerId"))
	if err != nil {
		return apierror.BadRequest("invalid player id")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	captainID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	err = h.removeMember.Execute(c.UserContext(), ucteam.RemoveMemberInput{
		TeamID:    teamID,
		PlayerID:  memberID,
		CaptainID: captainID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrTeamNotFound) {
			return apierror.NotFound("team")
		}
		if errors.Is(err, entity.ErrForbidden) {
			return apierror.Forbidden("only the team captain can remove members")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}
