package journal

import (
	"context"
	"strings"
	"testing"

	"journal/internal/models"
	"journal/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

func TestEntryBodyPutsThankfulsAboveActions(t *testing.T) {
	app := fiber.New()
	ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(ctx)
	ctx.Locals(utils.LocalCurrentUser, &models.User{Base: &models.Base{}})
	ctx.Locals(utils.LocalRatings, &[]*models.Rating{})
	ctx.Locals(utils.LocalJournalTypes, &[]*models.JournalType{})

	var out strings.Builder
	if err := EntryBody(ctx).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()

	journalForm := strings.Index(html, `id="journal-form"`)
	thankfuls := strings.Index(html, `class="thankfuls"`)
	actions := strings.Index(html, `class="action-items"`)
	if journalForm < 0 || thankfuls < 0 || actions < 0 {
		t.Fatalf("missing a section: journal %d, thankfuls %d, actions %d", journalForm, thankfuls, actions)
	}
	if !(journalForm < thankfuls && thankfuls < actions) {
		t.Errorf("want journal, thankfuls, actions; got positions %d, %d, %d", journalForm, thankfuls, actions)
	}
}
