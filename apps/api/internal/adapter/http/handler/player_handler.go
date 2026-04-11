package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucplayer "github.com/arenaforge/arenaforge/apps/api/internal/usecase/player"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

type PlayerHandler struct {
	getProfile     *ucplayer.GetProfileUseCase
	updateProfile  *ucplayer.UpdateProfileUseCase
	getTournaments *ucplayer.GetTournamentsUseCase
}

func NewPlayerHandler(
	getProfile *ucplayer.GetProfileUseCase,
	updateProfile *ucplayer.UpdateProfileUseCase,
	getTournaments *ucplayer.GetTournamentsUseCase,
) *PlayerHandler {
	return &PlayerHandler{
		getProfile:     getProfile,
		updateProfile:  updateProfile,
		getTournaments: getTournaments,
	}
}

// GET /api/v1/players/me
func (h *PlayerHandler) GetMe(c *fiber.Ctx) error {
	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	p, err := h.getProfile.Execute(c.UserContext(), playerID)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.JSON(p)
}

// PUT /api/v1/players/me
func (h *PlayerHandler) UpdateProfile(c *fiber.Ctx) error {
	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	var body struct {
		DisplayName string `json:"display_name"`
		Bio         string `json:"bio"`
		AvatarURL   string `json:"avatar_url"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	p, err := h.updateProfile.Execute(c.UserContext(), ucplayer.UpdateProfileInput{
		PlayerID:    playerID,
		DisplayName: body.DisplayName,
		Bio:         body.Bio,
		AvatarURL:   body.AvatarURL,
	})
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.JSON(p)
}

// GET /api/v1/players/:id
func (h *PlayerHandler) GetProfile(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid player id")
	}

	p, err := h.getProfile.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.JSON(p)
}

// GET /api/v1/players/me/tournaments
func (h *PlayerHandler) GetMyTournaments(c *fiber.Ctx) error {
	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("missing player identity")
	}

	out, err := h.getTournaments.Execute(c.UserContext(), playerID)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.JSON(out.Tournaments)
}
