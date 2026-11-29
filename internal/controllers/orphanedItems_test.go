package controllers

import (
	"io"
	"journal/internal/models"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Deleting an entry leaves its items holding the old journal id, and the item's
// forms keep posting it back.
func TestItemsOfDeletedEntryStayEditable(t *testing.T) {
	t.Setenv("CRYPTO_KEY", testCryptoKey)

	t.Run("action item can be completed", func(t *testing.T) {
		db, newUser := committedUsers(t)
		u := newUser()
		gone := uuid.New()
		item := models.ActionItem{Base: &models.Base{CreatorID: &u.ID, LastUpdaterID: &u.ID}, Text: "a", JournalID: &gone}
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
		code, body := servedPut(t, newAuthedTestApp(t, db, u, &ActionItemController{}), "/api/action-items/"+item.ID.String(),
			actionItemForm("a", "", "isComplete", "true", "journalId", gone.String()))
		if got := actionItemLoad(t, db, u)[0]; code != http.StatusOK || got.CompletedAt == nil {
			t.Fatalf("status %d %q, CompletedAt %v", code, body, got.CompletedAt)
		}
	})

	t.Run("a different unknown journal is still refused", func(t *testing.T) {
		db, newUser := committedUsers(t)
		u := newUser()
		item := models.ActionItem{Base: &models.Base{CreatorID: &u.ID, LastUpdaterID: &u.ID}, Text: "a"}
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
		code, _, _ := actionItemCall(t, db, u, http.MethodPut, "/api/action-items/"+item.ID.String(),
			actionItemForm("a", "", "journalId", uuid.NewString()))
		if got := actionItemLoad(t, db, u)[0]; code != http.StatusBadRequest || got.JournalID != nil {
			t.Fatalf("status %d, JournalID %v", code, got.JournalID)
		}
	})

	t.Run("thankful can be edited", func(t *testing.T) {
		db, newUser := committedUsers(t)
		u := newUser()
		gone := uuid.New()
		item := models.Thankful{Base: &models.Base{CreatorID: &u.ID, LastUpdaterID: &u.ID}, Text: "a", JournalID: &gone}
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
		code, body := servedPut(t, newAuthedTestApp(t, db, u, &ThankfulController{}),
			"/api/thankfuls/"+item.ID.String(), form("text", "b", "journalId", gone.String()))
		if code != http.StatusOK {
			t.Fatalf("status %d %q", code, body)
		}
	})
}

// servedPut goes through a real listener. Under app.Test the response is never
// rendered (see actionItemRequest), which hides failures after the save.
func servedPut(t *testing.T, app *fiber.App, path string, v url.Values) (int, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go app.Listener(ln)
	t.Cleanup(func() { app.Shutdown() })

	req, err := http.NewRequest(http.MethodPut, "http://"+ln.Addr().String()+path, strings.NewReader(v.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}
