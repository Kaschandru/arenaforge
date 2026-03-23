package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/usecase/tournament"
)

type TournamentHandler struct {
	createUC *tournament.CreateUseCase
}

func NewTournamentHandler(createUC *tournament.CreateUseCase) *TournamentHandler {
	return &TournamentHandler{createUC: createUC}
}

func (h *TournamentHandler) Create(c *fiber.Ctx) error {
	var input tournament.CreateInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	output, err := h.createUC.Execute(c.UserContext(), input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(output.Tournament)
}

func (h *TournamentHandler) List(c *fiber.Ctx) error {
	// TODO: implement listing with filters and pagination
	return c.JSON(fiber.Map{"tournaments": []any{}})
}

func (h *TournamentHandler) GetByID(c *fiber.Ctx) error {
	// TODO: implement get by ID
	return c.JSON(fiber.Map{"tournament": nil})
}
