package profile

import (
	"context"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"

	"journal/internal/models"
	"journal/internal/utils"
)

func TestBlurChoicesNeedAPlan(t *testing.T) {
	for status, subscribed := range map[string]bool{
		models.SubscriptionComped:   true,
		models.SubscriptionCanceled: false,
	} {
		app := fiber.New()
		c := app.AcquireCtx(&fasthttp.RequestCtx{})
		c.Locals(utils.LocalCurrentUser, &models.User{Base: &models.Base{}, SubscriptionStatus: status})

		var out strings.Builder
		if err := blurChoices(c).Render(context.Background(), &out); err != nil {
			t.Fatal(err)
		}
		app.ReleaseCtx(c)

		if got := strings.Contains(out.String(), "data-blur-choice="); got != subscribed {
			t.Errorf("%s: choices offered = %v, want %v", status, got, subscribed)
		}
	}
}

// Blurred text without a known group would ignore the user's choice.
func TestEveryBlurredElementHasAGroup(t *testing.T) {
	known := map[string]bool{}
	for _, group := range blurGroups {
		known[group.Value] = true
	}
	blurred := regexp.MustCompile(`\bcan-blur\b(\s+blur-group="([a-z]+)")?`)

	views := os.DirFS("..")
	err := fs.WalkDir(views, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".templ") {
			return err
		}
		source, err := fs.ReadFile(views, path)
		if err != nil {
			return err
		}
		for _, match := range blurred.FindAllStringSubmatch(string(source), -1) {
			if !known[match[2]] {
				t.Errorf("%s: can-blur needs a blur-group, got %q", path, match[2])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
