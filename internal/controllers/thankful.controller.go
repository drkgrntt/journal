package controllers

import (
	"errors"
	"journal/internal/logger"
	"journal/internal/middleware"
	"journal/internal/models"
	"journal/internal/utils"
	thankfulViews "journal/internal/web/thankful"
	"journal/internal/words"
	"math/rand/v2"
	"net/http"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	registerController(&ThankfulController{})
}

type ThankfulController struct {
	db    *gorm.DB
	api   fiber.Router
	views fiber.Router
}

func (c *ThankfulController) Init(db *gorm.DB, app *fiber.App) {
	c.db = db
	c.views = app.Group("thankfuls")
	c.api = app.Group("api/thankfuls")
}

func (c *ThankfulController) getThankful(ctx *fiber.Ctx) error {
	currentUser := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)

	id := ctx.Params("id")
	var thankful models.Thankful
	err := c.db.Where("id = ?", id).
		Where("creator_id = ?", currentUser.ID).
		Preload("Journal").
		First(&thankful).Error

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Thankful not found"})
	}
	ctx.Locals(utils.LocalThankful, &thankful)

	return ctx.Next()
}

func (c *ThankfulController) getThankfuls(ctx *fiber.Ctx) error {
	currentUser := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)

	var thankfuls []*models.Thankful
	tx := c.db.
		Preload("Journal.JournalType").
		Where("creator_id = ?", currentUser.ID).
		Order("created_at desc")

	journalTypeParam := ctx.Query("journalType")
	if journalTypeParam != "" {
		tx = tx.Where("journal_id IN (SELECT id FROM journals WHERE journal_type_id IN (SELECT id FROM journal_types WHERE code = ?))", journalTypeParam)
	}

	pageSize := 10
	page := ctx.QueryInt("page")
	tx = tx.Limit(pageSize + 1).Offset(page * pageSize)

	tx.Find(&thankfuls)
	ctx.Locals(utils.LocalThankfuls, &thankfuls)

	if len(thankfuls) > pageSize {
		thankfuls = thankfuls[:pageSize]
		hasMore := true
		nextPage := page + 1
		ctx.Locals(utils.LocalHasMore, &hasMore)
		ctx.Locals(utils.LocalNextPage, &nextPage)
	}

	return ctx.Next()
}

// linesPerWord is how many whole thankfuls a tapped word shows.
const linesPerWord = 5

// allThankfuls loads every thankful the user has written, decrypted, along with
// their texts in the same order. There's no limit on purpose: the words come
// from all of them.
func (c *ThankfulController) allThankfuls(userID uuid.UUID) ([]*models.Thankful, []string, error) {
	var thankfuls []*models.Thankful
	err := c.db.
		Select("text", "is_encrypted", "created_at").
		Where("creator_id = ?", userID).
		Find(&thankfuls).Error
	if err != nil {
		return nil, nil, err
	}
	texts := make([]string, len(thankfuls))
	for i, t := range thankfuls {
		texts[i] = t.Text
	}
	return thankfuls, texts, nil
}

func (c *ThankfulController) getThankfulWords(ctx *fiber.Ctx) error {
	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	// The page and its lines hold decrypted text; keep them out of caches.
	ctx.Set(fiber.HeaderCacheControl, "no-store")

	_, texts, err := c.allThankfuls(user.ID)
	if err != nil {
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).SendString("Error loading thankfuls")
	}
	cloud := words.Cloud(texts, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	ctx.Locals(utils.LocalThankfulWords, &cloud)

	return ctx.Next()
}

func (c *ThankfulController) getThankfulWordLines(ctx *fiber.Ctx) error {
	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	ctx.Set(fiber.HeaderCacheControl, "no-store")

	thankfuls, texts, err := c.allThankfuls(user.ID)
	if err != nil {
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error loading thankfuls"})
	}
	matches := words.Matching(texts, ctx.FormValue("word"))
	rand.Shuffle(len(matches), func(i, j int) { matches[i], matches[j] = matches[j], matches[i] })

	var lines []*models.Thankful
	for _, i := range matches[:min(len(matches), linesPerWord)] {
		lines = append(lines, thankfuls[i])
	}
	return utils.RenderComponent(thankfulViews.WordLines(lines), ctx)
}

func (c *ThankfulController) RegisterViewRoutes() {
	c.views.Use(middleware.RequireAuth)

	c.views.Get("/", c.getThankfulWords, utils.RenderPage(thankfulViews.WordsPage))
	c.views.Get("/:id/form", c.getThankful, c.getThankfulForm)
}

func (c *ThankfulController) RegisterApiRoutes() {
	c.api.Use(middleware.RequireAuth)

	c.api.Post("/", c.createThankful)
	c.api.Post("/words", c.getThankfulWordLines)
	c.api.Put("/:id", c.getThankful, c.updateThankful)
	c.api.Delete("/:id", c.getThankful, c.deleteThankful)
}

type ThankfulBody struct {
	Text      string `form:"text"`
	JournalID string `form:"journalId"`
}

func (c *ThankfulController) parseThankfulFromBody(ctx *fiber.Ctx, thankful *models.Thankful) error {
	var body ThankfulBody
	err := ctx.BodyParser(&body)
	if err != nil {
		return err
	}

	if body.Text == "" {
		return errors.New("text is required")
	}
	thankful.Text = body.Text

	// An item's forms post its journal id back unchanged, and that entry may
	// since have been deleted, so only a new link is checked.
	if body.JournalID != "" && (thankful.JournalID == nil || body.JournalID != thankful.JournalID.String()) {
		journalUuid, err := uuid.Parse(body.JournalID)
		if err != nil {
			return err
		}

		user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
		var journal models.Journal
		err = c.db.Where("id = ? AND creator_id = ?", journalUuid, user.ID).First(&journal).Error
		if err != nil {
			return errors.New("journal not found")
		}

		thankful.JournalID = &journalUuid
	}

	return nil
}

func (c *ThankfulController) getThankfulForm(ctx *fiber.Ctx) error {
	thankful := utils.GetLocal[models.Thankful](ctx, utils.LocalThankful)
	component := thankfulViews.Form(ctx, thankful.Journal, thankful)
	return utils.RenderComponent(component, ctx)
}

func (c *ThankfulController) createThankful(ctx *fiber.Ctx) error {
	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)

	clientID, err := parseClientID(ctx)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"message": "Bad request reading body"})
	}

	// A create the server has already seen (the first attempt's response was
	// lost) becomes an update of that thankful. Scoped to the current user.
	if clientID != "" {
		var existing models.Thankful
		err := c.db.Preload("Journal").
			Where("creator_id = ?", user.ID).
			Where("metadata->>'clientId' = ?", clientID).
			First(&existing).Error
		if err == nil {
			ctx.Locals(utils.LocalThankful, &existing)
			return c.updateThankful(ctx)
		}
	}

	var thankful models.Thankful
	err = c.parseThankfulFromBody(ctx, &thankful)
	if err != nil {
		logger.Warn(err.Error())
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"message": "Bad request reading body"})
	}

	thankful.Base = &models.Base{CreatorID: &user.ID, LastUpdaterID: &user.ID}
	if clientID != "" {
		thankful.Metadata, err = models.EncodeMetadata(models.ThankfulMetadata{ClientID: clientID})
		if err != nil {
			utils.SetRequestError(ctx, err)
			return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error creating thankful"})
		}
	}

	err = c.db.Create(&thankful).Error
	if err != nil {
		logger.Error(err.Error())
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error creating thankful"})
	}

	if thankful.HasJournal() {
		var journal models.Journal
		if c.db.Where("id = ?", thankful.JournalID).Limit(1).Find(&journal).RowsAffected == 1 {
			thankful.Journal = &journal
		}
	}

	ctx.Set("X-Item-Id", thankful.ID.String())
	components := []templ.Component{
		thankfulViews.ListItem(ctx, &thankful),
		thankfulViews.Form(ctx, thankful.Journal, nil),
	}

	return utils.RenderComponents(components, ctx)
}

func (c *ThankfulController) updateThankful(ctx *fiber.Ctx) error {
	thankful := utils.GetLocal[models.Thankful](ctx, utils.LocalThankful)

	err := c.parseThankfulFromBody(ctx, thankful)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"message": "Bad request reading body"})
	}

	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	thankful.Base.LastUpdaterID = &user.ID

	err = c.db.Save(thankful).Error
	if err != nil {
		logger.Error(err.Error())
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error updating journal"})
	}

	if thankful.HasJournal() {
		var journal models.Journal
		if c.db.Where("id = ?", thankful.JournalID).Limit(1).Find(&journal).RowsAffected == 1 {
			thankful.Journal = &journal
		}
	}

	ctx.Set("X-Item-Id", thankful.ID.String())
	components := []templ.Component{
		thankfulViews.ListItem(ctx, thankful),
		thankfulViews.Form(ctx, thankful.Journal, nil),
	}

	return utils.RenderComponents(components, ctx)
}

func (c *ThankfulController) deleteThankful(ctx *fiber.Ctx) error {
	thankful := utils.GetLocal[models.Thankful](ctx, utils.LocalThankful)

	err := c.db.Unscoped().Delete(thankful).Error
	if err != nil {
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error deleting thankful"})
	}

	return ctx.Status(http.StatusOK).JSON(thankful)
}
