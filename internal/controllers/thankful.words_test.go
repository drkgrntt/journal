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
	"gorm.io/gorm"
)

func thankfulSaying(t *testing.T, db *gorm.DB, u *models.User, text string) {
	t.Helper()
	if err := db.Create(&models.Thankful{Base: baseFor(u), Text: text}).Error; err != nil {
		t.Fatal(err)
	}
}

// thankfulWordsServer serves the thankful pages and API as u, or signed out,
// and returns its base URL. It listens for real because templ refuses to render
// under app.Test (see serve).
func thankfulWordsServer(t *testing.T, db *gorm.DB, u *models.User) string {
	t.Helper()
	c := &ThankfulController{}
	var app *fiber.App
	if u == nil {
		app = newTestApp(t, db, c)
	} else {
		app = newAuthedTestApp(t, db, u, c)
	}
	c.RegisterViewRoutes()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go app.Listener(ln)
	t.Cleanup(func() { app.Shutdown() })
	return "http://" + ln.Addr().String()
}

// call sends one request, without following redirects.
func call(t *testing.T, method, target string, v url.Values) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, target, strings.NewReader(v.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	if v != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(b)
}

func TestThankfulWordsShowOnlyYourOwn(t *testing.T) {
	t.Setenv("CRYPTO_KEY", testCryptoKey)
	db, newUser := committedUsers(t)
	a, b := newUser(), newUser()
	thankfulSaying(t, db, a, "the garden")
	thankfulSaying(t, db, b, "the lighthouse")
	base := thankfulWordsServer(t, db, a)

	res, page := call(t, http.MethodGet, base+"/thankfuls", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("page code = %d %s", res.StatusCode, page)
	}
	if !strings.Contains(page, ">garden<") {
		t.Error("page is missing your word")
	}
	if strings.Contains(page, "lighthouse") {
		t.Error("page shows someone else's word")
	}

	res, lines := call(t, http.MethodPost, base+"/api/thankfuls/words", form("word", "lighthouse"))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("lines code = %d", res.StatusCode)
	}
	if strings.Contains(lines, "the lighthouse") {
		t.Error("lines include someone else's thankful")
	}
}

func TestThankfulWordLines(t *testing.T) {
	t.Setenv("CRYPTO_KEY", testCryptoKey)
	db, newUser := committedUsers(t)
	u := newUser()
	for range 8 {
		thankfulSaying(t, db, u, "a walk by the river")
	}
	thankfulSaying(t, db, u, "hot soup")
	base := thankfulWordsServer(t, db, u)

	res, body := call(t, http.MethodPost, base+"/api/thankfuls/words", form("word", "walk"))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("code = %d %s", res.StatusCode, body)
	}
	if n := strings.Count(body, "a walk by the river"); n != 5 {
		t.Errorf("got %d lines, want 5", n)
	}
	if strings.Contains(body, "hot soup") {
		t.Error("a thankful without the word was included")
	}
}

func TestThankfulWordsEmptyAndNotCached(t *testing.T) {
	t.Setenv("CRYPTO_KEY", testCryptoKey)
	db, newUser := committedUsers(t)
	base := thankfulWordsServer(t, db, newUser())

	res, page := call(t, http.MethodGet, base+"/thankfuls", nil)
	if !strings.Contains(page, "Nothing here yet") {
		t.Error("empty page is missing its message")
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("page Cache-Control = %q", got)
	}
	res, _ = call(t, http.MethodPost, base+"/api/thankfuls/words", form("word", "walk"))
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("lines Cache-Control = %q", got)
	}
}

func TestThankfulWordsNeedSignIn(t *testing.T) {
	db, _ := committedUsers(t)
	base := thankfulWordsServer(t, db, nil)

	if res, _ := call(t, http.MethodGet, base+"/thankfuls", nil); res.StatusCode != http.StatusFound {
		t.Errorf("signed-out page code = %d, want redirect", res.StatusCode)
	}
	if res, _ := call(t, http.MethodPost, base+"/api/thankfuls/words", form("word", "walk")); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("signed-out lines code = %d, want 401", res.StatusCode)
	}
}
