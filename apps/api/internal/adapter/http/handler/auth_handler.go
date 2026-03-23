package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucauth "github.com/arenaforge/arenaforge/apps/api/internal/usecase/auth"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

// AuthHandler handles auth endpoints.
type AuthHandler struct {
	registerUC    *ucauth.RegisterUseCase
	loginUC       *ucauth.LoginUseCase
	refreshUC     *ucauth.RefreshUseCase
	meUC          *ucauth.MeUseCase
	assignRolesUC *ucauth.AssignRolesUseCase
}

func NewAuthHandler(
	registerUC *ucauth.RegisterUseCase,
	loginUC *ucauth.LoginUseCase,
	refreshUC *ucauth.RefreshUseCase,
	meUC *ucauth.MeUseCase,
	assignRolesUC *ucauth.AssignRolesUseCase,
) *AuthHandler {
	return &AuthHandler{
		registerUC:    registerUC,
		loginUC:       loginUC,
		refreshUC:     refreshUC,
		meUC:          meUC,
		assignRolesUC: assignRolesUC,
	}
}

// authResponse mirrors the LoginResponse type expected by the frontend authApi.
type authResponse struct {
	Token        string   `json:"token"`
	RefreshToken string   `json:"refreshToken,omitempty"`
	User         authUser `json:"user"`
}

type authUser struct {
	PlayerID string   `json:"playerId"`
	TenantID string   `json:"tenantId"`
	Email    string   `json:"email"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	Provider string   `json:"provider"`
}

// Register godoc
// POST /api/v1/auth/register
// Body: { "email": "...", "password": "...", "displayName": "..." }
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var input ucauth.RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	out, err := h.registerUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrEmailAlreadyExists) {
			return apierror.Conflict("email already registered")
		}
		return apierror.BadRequest(err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(authResponse{
		Token:        out.Token,
		RefreshToken: out.RefreshToken,
		User: authUser{
			PlayerID: out.Player.ID.String(),
			TenantID: out.Player.TenantID.String(),
			Email:    out.Player.Email,
			Username: out.Player.Username,
			Roles:    out.Player.Roles,
			Provider: "jwt",
		},
	})
}

// Login godoc
// POST /api/v1/auth/login
// Body: { "email": "...", "password": "..." }
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var input ucauth.LoginInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	out, err := h.loginUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			return apierror.Unauthorized("invalid email or password")
		}
		return apierror.BadRequest(err.Error())
	}

	return c.JSON(authResponse{
		Token:        out.Token,
		RefreshToken: out.RefreshToken,
		User: authUser{
			PlayerID: out.Player.ID.String(),
			TenantID: out.Player.TenantID.String(),
			Email:    out.Player.Email,
			Username: out.Player.Username,
			Roles:    out.Player.Roles,
			Provider: "jwt",
		},
	})
}

// Logout godoc
// POST /api/v1/auth/logout
// Stateless JWT — client discards the token; server has no session to invalidate.
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Refresh godoc
// POST /api/v1/auth/refresh
// Body: { "refreshToken": "..." }
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var input ucauth.RefreshInput
	if err := c.BodyParser(&input); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	out, err := h.refreshUC.Execute(c.UserContext(), input)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRefreshToken) {
			return apierror.Unauthorized("invalid or expired refresh token")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.JSON(fiber.Map{
		"token":        out.Token,
		"refreshToken": out.RefreshToken,
	})
}

// Me godoc
// GET /api/v1/auth/me
// Returns the currently authenticated player's profile.
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, err := parseUUID(playerIDStr)
	if err != nil {
		return apierror.Unauthorized("invalid player identity")
	}
	player, err := h.meUC.Execute(c.UserContext(), playerID)
	if err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.Internal()
	}
	return c.JSON(authUser{
		PlayerID: player.ID.String(),
		TenantID: player.TenantID.String(),
		Email:    player.Email,
		Username: player.Username,
		Roles:    player.Roles,
		Provider: "jwt",
	})
}

// AssignRoles godoc
// PUT /api/v1/players/:id/roles
// Body: { "roles": ["tenant_admin", "player"] }
// Requires tenant_admin role.
func (h *AuthHandler) AssignRoles(c *fiber.Ctx) error {
	playerID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid player id")
	}
	var body struct {
		Roles []string `json:"roles"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	input := ucauth.AssignRolesInput{PlayerID: playerID, Roles: body.Roles}
	if err := h.assignRolesUC.Execute(c.UserContext(), input); err != nil {
		if errors.Is(err, entity.ErrPlayerNotFound) {
			return apierror.NotFound("player")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
