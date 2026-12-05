package controllers

import (
	"errors"
	"fmt"
	gormlogger "gorm.io/gorm/logger"
	"journal/internal/emails"
	"journal/internal/jobs"
	"journal/internal/logger"
	"journal/internal/middleware"
	"journal/internal/models"
	"journal/internal/utils"
	"journal/internal/web/recurringActionItems"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/go-co-op/gocron/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	registerController(&RecurringActionItemController{})
}

type RecurringActionItemController struct {
	db    *gorm.DB
	api   fiber.Router
	views fiber.Router
}

func (c *RecurringActionItemController) Init(db *gorm.DB, app *fiber.App) {
	c.db = db
	c.views = app.Group("recurring-action-items")
	c.api = app.Group("api/recurring-action-items")

	c.registerCrons()
}

// cronsEnabled lets tests turn the background scheduler off, so building a
// controller for a test doesn't leave a once-a-minute job running.
var cronsEnabled = true

func (c *RecurringActionItemController) registerCrons() {
	if !cronsEnabled {
		return
	}
	s, err := gocron.NewScheduler()
	if err != nil {
		logger.Error("Error starting scheduler", "error", err.Error())
		return
	}

	// Create the next time
	_, err = s.NewJob(
		gocron.DurationJob(time.Minute),
		gocron.NewTask(c.createActionItems),
	)
	if err != nil {
		logger.Error("Error starting scheduler", "error", err.Error())
	}

	s.Start()
}

func (c *RecurringActionItemController) createActionItems() {
	c.createActionItemsAt(time.Now())
}

// createActionItemsAt is createActionItems with the clock passed in, so tests
// can pin the time.
func (c *RecurringActionItemController) createActionItemsAt(now time.Time) {
	var recurringActionItems []*models.RecurringActionItem
	c.db.
		Session(&gorm.Session{
			Logger: gormlogger.Default.LogMode(gormlogger.Error),
			// Skip the decryption step as it can be slow and isn't needed
			SkipHooks: true,
		}).
		Preload(
			"ActionItems",
			func(tx *gorm.DB) *gorm.DB {
				return tx.Order("created_at DESC")
			},
		).
		Where("starts_at <= ?", now).
		Find(&recurringActionItems)

	subscribed := c.subscribedCreators(recurringActionItems)

	var actionItems []*models.ActionItem
	var emailItems []*models.ActionItem
	for _, recurringActionItem := range recurringActionItems {
		// A routine whose owner's plan has lapsed just waits; it picks up
		// again whenever the plan does.
		if !subscribed[*recurringActionItem.CreatorID] {
			continue
		}

		if !recurringActionItem.DueAt(now) {
			if recurringActionItem.Frequency <= 0 && len(recurringActionItem.ActionItems) > 0 {
				logger.Warn("Recurring action item has a non-positive frequency, skipping", "id", recurringActionItem.ID)
			}
			continue
		}

		actionItem := models.ActionItem{
			Text: recurringActionItem.Text,
			// Since we're skipping the encryption step, we can just set this to true
			IsEncrypted:           true,
			RecurringActionItemID: &recurringActionItem.ID,
			Base: &models.Base{
				CreatorID:     recurringActionItem.CreatorID,
				LastUpdaterID: recurringActionItem.LastUpdaterID,
			},
		}
		actionItems = append(actionItems, &actionItem)
		if recurringActionItem.EmailMe {
			emailItems = append(emailItems, &actionItem)
		}
	}

	if len(actionItems) == 0 {
		// logger.Info("No recurring action items to create")
		return
	}

	// logger.Info("Creating recurring action items", "count", len(actionItems))
	err := c.db.
		Session(&gorm.Session{
			// Skip the encryption step as it can be slow and isn't needed
			SkipHooks: true,
		}).
		Create(actionItems).Error
	if err != nil {
		logger.Error(err.Error())
		return
	}

	c.emailRoutineOwners(emailItems)
}

// emailRoutineOwners sends one short email to each owner (once, even if several
// of their routines came up together) who asked to be emailed. Like the daily
// reminder email it only goes to a confirmed address, and it never contains
// the routine's text: jobs are stored unencrypted, and the text is private.
// The link names the new action items by ID so the page can highlight them. The
// IDs sit in the fragment, which browsers don't send to the server.
func (c *RecurringActionItemController) emailRoutineOwners(items []*models.ActionItem) {
	if len(items) == 0 {
		return
	}
	var ids []uuid.UUID
	itemIDs := map[uuid.UUID][]string{}
	for _, item := range items {
		owner := *item.CreatorID
		if _, seen := itemIDs[owner]; !seen {
			ids = append(ids, owner)
		}
		itemIDs[owner] = append(itemIDs[owner], item.ID.String())
	}
	var users []*models.User
	err := c.db.
		Session(&gorm.Session{Logger: gormlogger.Default.LogMode(gormlogger.Error), SkipHooks: true}).
		Select("id", "email", "first_name", "last_name", "email_confirmed_at").
		Where("id IN ?", ids).
		Where("email_confirmed_at IS NOT NULL").
		Find(&users).Error
	if err != nil {
		logger.Error("Error loading routine email recipients", "error", err.Error())
		return
	}
	for _, user := range users {
		data := &jobs.EmailData{
			Name: emails.GENERAL,
			Variables: &emails.GeneralVariables{
				Subject: "A routine is ready",
				Message: fmt.Sprintf("A routine of yours just came up. Whenever you're ready: %s/dashboard#new=%s", os.Getenv("ROOT_URL"), strings.Join(itemIDs[user.ID], ",")),
			},
			Recipients: []*emails.EmailRecipient{{Name: user.FullName(), Email: user.Email}},
		}
		if _, err := jobs.ScheduleEmailJob(user.ID, data, time.Now()); err != nil {
			logger.Error("Error queueing routine email", "error", err.Error())
		}
	}
}

// subscribedCreators reports which of the routines' owners currently have the
// paid features on. Only the subscription columns are loaded.
func (c *RecurringActionItemController) subscribedCreators(routines []*models.RecurringActionItem) map[uuid.UUID]bool {
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, r := range routines {
		if r.CreatorID != nil && !seen[*r.CreatorID] {
			seen[*r.CreatorID] = true
			ids = append(ids, *r.CreatorID)
		}
	}

	result := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return result
	}
	var users []*models.User
	err := c.db.
		Session(&gorm.Session{Logger: gormlogger.Default.LogMode(gormlogger.Error), SkipHooks: true}).
		Select("id", "subscription_status", "trial_ends_at", "current_period_end").
		Where("id IN ?", ids).
		Find(&users).Error
	if err != nil {
		logger.Error("Error loading routine owners", "error", err.Error())
		return result
	}
	for _, u := range users {
		result[u.ID] = u.IsSubscribed()
	}
	return result
}

func (c *RecurringActionItemController) getRecurringActionItem(ctx *fiber.Ctx) error {
	currentUser := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)

	id := ctx.Params("id")
	var recurringActionItem models.RecurringActionItem
	err := c.db.Where("id = ?", id).
		Where("creator_id = ?", currentUser.ID).
		First(&recurringActionItem).Error

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "RecurringActionItem not found"})
	}
	ctx.Locals(utils.LocalRecurringActionItem, &recurringActionItem)

	return ctx.Next()
}

func (c *RecurringActionItemController) RegisterViewRoutes() {
	c.views.Use(middleware.RequireAuth)

	c.views.Get("/:id/form", c.getRecurringActionItem, c.getRecurringActionItemForm)
}

func (c *RecurringActionItemController) RegisterApiRoutes() {
	c.api.Use(middleware.RequireAuth)

	// Creating needs an active plan; editing, pausing, resuming or deleting what
	// already exists never does.
	c.api.Post("/", middleware.RequireSubscription, c.createRecurringActionItem)
	c.api.Put("/:id", c.getRecurringActionItem, c.updateRecurringActionItem)
	c.api.Put("/:id/pause", c.getRecurringActionItem, c.pauseRecurringActionItem)
	c.api.Put("/:id/resume", c.getRecurringActionItem, c.resumeRecurringActionItem)
	c.api.Delete("/:id", c.getRecurringActionItem, c.deleteRecurringActionItem)
}

type RecurringActionItemBody struct {
	Text            string `form:"text"`
	StartsAt        int    `form:"startsAt"`
	Frequency       int    `form:"frequency"`
	HourlyFrequency int    `form:"hourlyFrequency"`
	EmailMe         string `form:"emailMe"`
}

func (c *RecurringActionItemController) parseRecurringActionItemFromBody(ctx *fiber.Ctx, recurringActionItem *models.RecurringActionItem) error {
	var body RecurringActionItemBody
	err := ctx.BodyParser(&body)
	if err != nil {
		return err
	}

	if body.Text == "" {
		return errors.New("text is required")
	}
	recurringActionItem.Text = body.Text
	recurringActionItem.EmailMe = body.EmailMe == "true" || body.EmailMe == "on"

	if body.StartsAt != 0 {
		date := time.UnixMilli(int64(body.StartsAt))
		recurringActionItem.StartsAt = &date
	} else if recurringActionItem.StartsAt != nil {
		recurringActionItem.StartsAt = nil
	}

	var duration time.Duration
	if body.Frequency == 0 {
		if body.HourlyFrequency == 0 {
			return errors.New("frequency is required")
		}
		duration = time.Duration(body.HourlyFrequency) * time.Hour
	} else {
		duration = time.Duration(body.Frequency) * time.Millisecond
	}
	recurringActionItem.Frequency = duration

	return nil
}

func (c *RecurringActionItemController) getRecurringActionItemForm(ctx *fiber.Ctx) error {
	recurringActionItem := utils.GetLocal[models.RecurringActionItem](ctx, utils.LocalRecurringActionItem)
	component := recurringActionItems.Form(ctx, recurringActionItem)
	return utils.RenderComponent(component, ctx)
}

func (c *RecurringActionItemController) createRecurringActionItem(ctx *fiber.Ctx) error {
	var recurringActionItem models.RecurringActionItem
	err := c.parseRecurringActionItemFromBody(ctx, &recurringActionItem)
	if err != nil {
		logger.Warn(err.Error())
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"message": "Bad request reading body"})
	}

	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	recurringActionItem.Base = &models.Base{CreatorID: &user.ID, LastUpdaterID: &user.ID}

	err = c.db.Create(&recurringActionItem).Error
	if err != nil {
		logger.Error(err.Error())
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error creating action item"})
	}

	components := []templ.Component{
		recurringActionItems.ListItem(ctx, &recurringActionItem),
		recurringActionItems.Form(ctx, nil),
	}

	return utils.RenderComponents(components, ctx)
}

func (c *RecurringActionItemController) updateRecurringActionItem(ctx *fiber.Ctx) error {
	recurringActionItem := utils.GetLocal[models.RecurringActionItem](ctx, utils.LocalRecurringActionItem)

	err := c.parseRecurringActionItemFromBody(ctx, recurringActionItem)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"message": "Bad request reading body"})
	}

	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	recurringActionItem.Base.LastUpdaterID = &user.ID

	err = c.db.Save(recurringActionItem).Error
	if err != nil {
		logger.Error(err.Error())
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error updating recurring action item"})
	}

	components := []templ.Component{
		recurringActionItems.ListItem(ctx, recurringActionItem),
		recurringActionItems.Form(ctx, nil),
	}

	return utils.RenderComponents(components, ctx)
}

// Pausing stops new action items; ones already created are left alone. Resuming
// goes back to the normal schedule rule, so nothing is backfilled.
func (c *RecurringActionItemController) pauseRecurringActionItem(ctx *fiber.Ctx) error {
	recurringActionItem := utils.GetLocal[models.RecurringActionItem](ctx, utils.LocalRecurringActionItem)
	pausedAt := recurringActionItem.PausedAt
	if pausedAt == nil {
		now := time.Now().UTC()
		pausedAt = &now
	}
	return c.setPausedAt(ctx, recurringActionItem, pausedAt)
}

func (c *RecurringActionItemController) resumeRecurringActionItem(ctx *fiber.Ctx) error {
	recurringActionItem := utils.GetLocal[models.RecurringActionItem](ctx, utils.LocalRecurringActionItem)
	return c.setPausedAt(ctx, recurringActionItem, nil)
}

func (c *RecurringActionItemController) setPausedAt(ctx *fiber.Ctx, recurringActionItem *models.RecurringActionItem, pausedAt *time.Time) error {
	user := utils.GetLocal[models.User](ctx, utils.LocalCurrentUser)
	// UpdateColumns skips the save hooks, which would re-encrypt the text.
	err := c.db.Model(&models.RecurringActionItem{}).
		Where("id = ?", recurringActionItem.ID).
		UpdateColumns(map[string]any{
			"paused_at":       pausedAt,
			"updated_at":      time.Now().UTC(),
			"last_updater_id": user.ID,
		}).Error
	if err != nil {
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error updating recurring action item"})
	}
	recurringActionItem.PausedAt = pausedAt

	return utils.RenderComponent(recurringActionItems.ListItem(ctx, recurringActionItem), ctx)
}

func (c *RecurringActionItemController) deleteRecurringActionItem(ctx *fiber.Ctx) error {
	recurringActionItem := utils.GetLocal[models.RecurringActionItem](ctx, utils.LocalRecurringActionItem)

	err := c.db.Unscoped().Delete(recurringActionItem).Error
	if err != nil {
		utils.SetRequestError(ctx, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"message": "Error deleting recurring action item"})
	}

	return ctx.Status(http.StatusOK).JSON(recurringActionItem)
}
