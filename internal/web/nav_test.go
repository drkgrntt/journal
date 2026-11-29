package web

import (
	"context"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"

	"journal/internal/models"
	"journal/internal/utils"
)

func TestSignedInNav(t *testing.T) {
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(c)
	c.Locals(utils.LocalCurrentUser, &models.User{Base: &models.Base{}})

	var out strings.Builder
	if err := Nav(c).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()

	// Anything hidden on phones must be reachable from the tab bar instead.
	for _, item := range tabItems {
		want := `<li class="list-item in-tab-bar"><a class="link" href="` + item.Href + `">`
		if !strings.Contains(html, want) {
			t.Errorf("menu is missing %q marked as in the tab bar", item.Href)
		}
	}
	if got := strings.Count(html, "in-tab-bar"); got != len(tabItems) {
		t.Errorf("%d links are hidden on phones, want %d", got, len(tabItems))
	}
	for _, href := range []string{"/action-items", "/thankfuls"} {
		if !strings.Contains(html, `<li class="list-item"><a class="link" href="`+href+`">`) {
			t.Errorf("%q should show in the menu at every width", href)
		}
	}
	for _, gone := range []string{"/journal/new", "/reminders", "/api/auth/logout"} {
		if strings.Contains(html, gone) {
			t.Errorf("menu still links to %q", gone)
		}
	}
}
