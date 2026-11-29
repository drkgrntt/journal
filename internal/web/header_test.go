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

// Signed-out visitors get light/dark in the header; signed-in users get
// "reveal for now" instead and set light/dark on their profile.
func TestHeaderButton(t *testing.T) {
	for _, signedIn := range []bool{false, true} {
		app := fiber.New()
		c := app.AcquireCtx(&fasthttp.RequestCtx{})
		if signedIn {
			c.Locals(utils.LocalCurrentUser, &models.User{Base: &models.Base{}})
		}

		var out strings.Builder
		if err := Header(c).Render(context.Background(), &out); err != nil {
			t.Fatal(err)
		}
		app.ReleaseCtx(c)

		if got := strings.Contains(out.String(), "toggleTheme()"); got == signedIn {
			t.Errorf("signed in %v: light/dark button present = %v", signedIn, got)
		}
		if got := strings.Contains(out.String(), `id="reveal-toggle"`); got != signedIn {
			t.Errorf("signed in %v: reveal button present = %v", signedIn, got)
		}
	}
}
