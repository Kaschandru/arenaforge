package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucauth "github.com/arenaforge/arenaforge/apps/api/internal/usecase/auth"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
)

// AuthHandler handles POST /auth/register, POST /auth/login, POST /auth/logout.
type AuthHandler struct {
	registerUC *ucauth.RegisterUseCase
	loginUC    *ucauth.LoginUseCase
}

func NewAuthHandler(registerUC *ucauth.RegisterUseCase, loginUC *ucauth.LoginUseCase) *AuthHandler {
	return &AuthHandler{registerUC: registerUC, loginUC: loginUC}
}

// authResponse mirrors the LoginResponse type expected by the frontend authApi.
type authResponse struct {
	Token string     `json:"token"`
	User  authUser   `json:"user"`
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
		Token: out.Token,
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
		Token: out.Token,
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
