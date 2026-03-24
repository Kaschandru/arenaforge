package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/arenaforge/arenaforge/apps/api/internal/domain/entity"
	ucgame "github.com/arenaforge/arenaforge/apps/api/internal/usecase/game"
	"github.com/arenaforge/arenaforge/apps/api/pkg/apierror"
	"github.com/arenaforge/arenaforge/apps/api/pkg/pagination"
)

type GameHandler struct {
	create        *ucgame.CreateUseCase
	list          *ucgame.ListUseCase
	get           *ucgame.GetUseCase
	update        *ucgame.UpdateUseCase
	delete        *ucgame.DeleteUseCase
	uploadBuild   *ucgame.UploadBuildUseCase
	listBuilds    *ucgame.ListBuildsUseCase
	activateBuild *ucgame.ActivateBuildUseCase
	getBuildURL   *ucgame.GetBuildURLUseCase
}

func NewGameHandler(
	create *ucgame.CreateUseCase,
	list *ucgame.ListUseCase,
	get *ucgame.GetUseCase,
	update *ucgame.UpdateUseCase,
	del *ucgame.DeleteUseCase,
	uploadBuild *ucgame.UploadBuildUseCase,
	listBuilds *ucgame.ListBuildsUseCase,
	activateBuild *ucgame.ActivateBuildUseCase,
	getBuildURL *ucgame.GetBuildURLUseCase,
) *GameHandler {
	return &GameHandler{
		create:        create,
		list:          list,
		get:           get,
		update:        update,
		delete:        del,
		uploadBuild:   uploadBuild,
		listBuilds:    listBuilds,
		activateBuild: activateBuild,
		getBuildURL:   getBuildURL,
	}
}

// POST /api/v1/games
func (h *GameHandler) Create(c *fiber.Ctx) error {
	var body struct {
		Title        string   `json:"title"`
		Description  string   `json:"description"`
		Genre        []string `json:"genre"`
		PlatformTags []string `json:"platform_tags"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}
	if body.Title == "" {
		return apierror.BadRequest("title is required")
	}

	playerIDStr, _ := c.Locals("player_id").(string)
	playerID, _ := parseUUID(playerIDStr)

	out, err := h.create.Execute(c.UserContext(), ucgame.CreateInput{
		Title:        body.Title,
		Description:  body.Description,
		Genre:        body.Genre,
		PlatformTags: body.PlatformTags,
		CreatedBy:    playerID,
	})
	if err != nil {
		if errors.Is(err, entity.ErrGameSlugTaken) {
			return apierror.Conflict("a game with this title already exists")
		}
		return apierror.Internal()
	}
	return c.Status(fiber.StatusCreated).JSON(out.Game)
}

// GET /api/v1/games
func (h *GameHandler) List(c *fiber.Ctx) error {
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

// GET /api/v1/games/:id
func (h *GameHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	g, err := h.get.Execute(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		return apierror.Internal()
	}
	return c.JSON(g)
}

// PUT /api/v1/games/:id
func (h *GameHandler) Update(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	var body struct {
		Title        string         `json:"title"`
		Description  string         `json:"description"`
		Genre        []string       `json:"genre"`
		PlatformTags []string       `json:"platform_tags"`
		Status       string         `json:"status"`
		ThumbnailURL string         `json:"thumbnail_url"`
		Screenshots  []string       `json:"screenshots"`
		Settings     map[string]any `json:"settings"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierror.BadRequest("invalid request body")
	}

	g, err := h.update.Execute(c.UserContext(), ucgame.UpdateInput{
		ID:           id,
		Title:        body.Title,
		Description:  body.Description,
		Genre:        body.Genre,
		PlatformTags: body.PlatformTags,
		Status:       entity.GameStatus(body.Status),
		ThumbnailURL: body.ThumbnailURL,
		Screenshots:  body.Screenshots,
		Settings:     body.Settings,
	})
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		if errors.Is(err, entity.ErrGameSlugTaken) {
			return apierror.Conflict("a game with this title already exists")
		}
		return apierror.Internal()
	}
	return c.JSON(g)
}

// DELETE /api/v1/games/:id
func (h *GameHandler) Delete(c *fiber.Ctx) error {
	id, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	if err := h.delete.Execute(c.UserContext(), id); err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// POST /api/v1/games/:id/builds  (multipart/form-data, field: "build")
func (h *GameHandler) UploadBuild(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}

	file, err := c.FormFile("build")
	if err != nil {
		return apierror.BadRequest("build file is required (multipart field: build)")
	}

	const maxSize = 100 * 1024 * 1024 // 100 MB
	if file.Size > maxSize {
		return apierror.BadRequest("build file exceeds 100 MB limit")
	}

	f, err := file.Open()
	if err != nil {
		return apierror.Internal()
	}
	defer f.Close()

	data := make([]byte, file.Size)
	if _, err := f.Read(data); err != nil {
		return apierror.Internal()
	}

	version := c.FormValue("version", "1.0.0")

	out, err := h.uploadBuild.Execute(c.UserContext(), ucgame.UploadBuildInput{
		GameID:  gameID,
		Version: version,
		Data:    data,
	})
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		return apierror.BadRequest(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(out.Build)
}

// GET /api/v1/games/:id/builds
func (h *GameHandler) ListBuilds(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	builds, err := h.listBuilds.Execute(c.UserContext(), gameID)
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		return apierror.Internal()
	}
	return c.JSON(builds)
}

// PUT /api/v1/games/:id/builds/:buildId/activate
func (h *GameHandler) ActivateBuild(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	buildID, err := parseUUID(c.Params("buildId"))
	if err != nil {
		return apierror.BadRequest("invalid build id")
	}
	if err := h.activateBuild.Execute(c.UserContext(), gameID, buildID); err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		if errors.Is(err, entity.ErrBuildNotFound) {
			return apierror.NotFound("build")
		}
		return apierror.Internal()
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// GET /api/v1/games/:id/builds/:buildId/url
func (h *GameHandler) GetBuildURL(c *fiber.Ctx) error {
	gameID, err := parseUUID(c.Params("id"))
	if err != nil {
		return apierror.BadRequest("invalid game id")
	}
	buildID, err := parseUUID(c.Params("buildId"))
	if err != nil {
		return apierror.BadRequest("invalid build id")
	}
	url, err := h.getBuildURL.Execute(c.UserContext(), gameID, buildID)
	if err != nil {
		if errors.Is(err, entity.ErrGameNotFound) {
			return apierror.NotFound("game")
		}
		if errors.Is(err, entity.ErrBuildNotFound) {
			return apierror.NotFound("build")
		}
		return apierror.Internal()
	}
	return c.JSON(fiber.Map{"url": url})
}
