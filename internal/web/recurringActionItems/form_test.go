package recurringActionItems

import (
	"context"
	"strings"
	"testing"
	"time"

	"journal/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
)

func renderForm(t *testing.T, item *models.RecurringActionItem) string {
	t.Helper()
	app := fiber.New()
	ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(ctx)

	var out strings.Builder
	if err := Form(ctx, item).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestNewRoutineFormOffersBothSuggestions(t *testing.T) {
	html := renderForm(t, nil)
	for _, text := range []string{
		"Write down something you&#39;re thankful for",
		"Write about something good lately",
	} {
		if !strings.Contains(html, text) {
			t.Errorf("new routine form is missing %q", text)
		}
	}
}

// Tapping a suggestion overwrites the text field, so the edit form must not offer them.
func TestEditRoutineFormOffersNoSuggestions(t *testing.T) {
	startsAt := time.Now()
	html := renderForm(t, &models.RecurringActionItem{
		Base:      &models.Base{ID: uuid.New()},
		Text:      "Stretch",
		StartsAt:  &startsAt,
		Frequency: 24 * time.Hour,
	})
	if strings.Contains(html, "suggestRoutine") {
		t.Error("edit form offers suggestions")
	}
}
