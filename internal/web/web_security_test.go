package web_test

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

func code(secret string) string {
	c, _ := totp.GenerateCodeCustom(secret, time.Now(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	return c
}

func TestTwoFactorFlow(t *testing.T) {
	b := signedIn(t)
	_, page := b.get("/settings/two-factor")
	m := regexp.MustCompile(`secret-key">([A-Z2-7 ]+)<`).FindStringSubmatch(page)
	must(t, m != nil && strings.Contains(page, "data:image/png;base64,"), "setup page has no secret or QR code")
	secret := strings.ReplaceAll(m[1], " ", "")
	st, page := b.post("/settings/two-factor/enable", url.Values{"code": {code(secret)}, "password": {"owner-pass"}})
	must(t, st == 200 && strings.Contains(page, "Two-factor sign-in is on"), "enable: %d", st)
	recovery := regexp.MustCompile(`<li>([a-z2-7]{5}-[a-z2-7]{5})</li>`).FindAllStringSubmatch(page, -1)
	must(t, len(recovery) == 10, "expected 10 recovery codes, got %d", len(recovery))

	// A fresh browser: the password alone is not a session.
	other := &browser{t: t, srv: b.srv, client: &http.Client{Jar: newJar()}}
	other.get("/login")
	st, page = other.post("/login", url.Values{"username": {"owner"}, "password": {"owner-pass"}})
	must(t, st == 200 && strings.Contains(page, "Enter your code"), "no second step")
	st, _ = other.get("/settings")
	must(t, strings.Contains(lastURL(other, "/settings"), "/login"), "settings reachable before the second step")
	other.get("/login/two-factor")
	st, page = other.post("/login/two-factor", url.Values{"code": {recovery[0][1]}})
	must(t, st == 200 && strings.Contains(page, "9 left"), "recovery code sign-in: %d", st)
	other.post("/logout", url.Values{})
	other.get("/login")
	other.post("/login", url.Values{"username": {"owner"}, "password": {"owner-pass"}})
	st, page = other.post("/login/two-factor", url.Values{"code": {recovery[0][1]}})
	must(t, st == 400 && strings.Contains(page, "wrong or was already used"), "a recovery code worked twice")
}

func newJar() http.CookieJar {
	j, _ := cookieJar()
	return j
}

func lastURL(b *browser, path string) string {
	resp, err := b.client.Get(b.srv.URL + path)
	if err != nil {
		return ""
	}
	resp.Body.Close()
	return resp.Request.URL.Path
}

func TestCorruptUserFileBlocksSetup(t *testing.T) {
	b := start(t)
	must(t, os.WriteFile(storage.UserFile, []byte("{broken"), 0o600) == nil, "write")
	st, page := b.get("/setup")
	must(t, st == 503 && strings.Contains(page, "Accounts file unreadable"), "setup open over a damaged user.json: %d", st)
}

func TestCorruptConfigIsNeverOverwritten(t *testing.T) {
	b := signedIn(t)
	must(t, os.WriteFile(storage.ConfigFile, []byte(`{"FEEDS": [`), 0o600) == nil, "write")
	st, page := b.post("/add", url.Values{"url": {"https://a.test/"}, "interval_value": {"5"}, "interval_unit": {"minutes"},
		"dest_type": {"webhook"}, "dest_url": {"https://hook.test/"}})
	must(t, st == 200 && strings.Contains(page, "config.json can not be read"), "no error shown: %d", st)
	data, _ := os.ReadFile(storage.ConfigFile)
	must(t, string(data) == `{"FEEDS": [`, "config.json was overwritten")
}

func TestInfiniteIntervalIsAFormError(t *testing.T) {
	b := signedIn(t)
	b.get("/add")
	st, page := b.post("/add", url.Values{"url": {"https://a.test/"}, "interval_value": {"inf"}, "interval_unit": {"minutes"},
		"dest_type": {"webhook"}, "dest_url": {"https://hook.test/"}})
	must(t, st == 400 && strings.Contains(page, "Check at most every 30 seconds"), "got %d", st)
}

func TestPasswordSprayingIsThrottledPerAddress(t *testing.T) {
	b := signedIn(t)
	other := &browser{t: t, srv: b.srv, client: &http.Client{Jar: newJar()}}
	other.get("/login")
	var st int
	for i := 0; i < 21; i++ {
		st, _ = other.post("/login", url.Values{"username": {"user" + itoa(i)}, "password": {"guess"}})
	}
	must(t, st == 429, "21 usernames from one address were not slowed down: %d", st)
}

func TestLoginDoesNotRedirectOffSite(t *testing.T) {
	b := signedIn(t)
	other := &browser{t: t, srv: b.srv, client: &http.Client{Jar: newJar(), CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}}
	other.get("/login")
	form := url.Values{"username": {"owner"}, "password": {"owner-pass"}, "csrf_token": {other.csrf}}
	resp, _ := other.client.PostForm(b.srv.URL+"/login?next=//evil.example/x", form)
	must(t, resp.Header.Get("Location") == "/", "redirected to %q", resp.Header.Get("Location"))
}

func TestOversizedScriptRequestGetsJSON(t *testing.T) {
	b := signedIn(t)
	big := strings.Repeat("x", 6<<20)
	req, _ := http.NewRequest("POST", b.srv.URL+"/api/preview", strings.NewReader("url="+big))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Requested-With", "fetch")
	req.Header.Set("X-CSRF-Token", b.csrf)
	resp, err := b.client.Do(req)
	must(t, err == nil && resp.StatusCode == 413 && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json"),
		"oversized request: %v %v", resp, err)
}

func TestManagersAndRoles(t *testing.T) {
	b := signedIn(t)
	b.get("/settings/users/add")
	st, _ := b.post("/settings/users/add", url.Values{"username": {"helper"}, "password": {"helper-pass"}, "role": {"super_admin"}})
	must(t, st == 200, "add user: %d", st)
	list, _ := users.Load(true)
	must(t, len(list) == 2 && list[1].Role == "super_admin", "%+v", list)
	owner := list[0]
	st, page := b.post("/settings/users/delete/"+owner.ID, url.Values{})
	must(t, st == 200 && strings.Contains(page, "does not allow"), "the owner could delete themselves")
	st, page = b.post("/settings/users/delete/"+list[1].ID, url.Values{})
	must(t, st == 200 && strings.Contains(page, "Deleted helper"), "delete: %s", page)
}

func TestOversizedUploadGoesBackToItsPage(t *testing.T) {
	b := signedIn(t)
	req, _ := http.NewRequest("POST", b.srv.URL+"/feeds/opml/import", strings.NewReader("x="+strings.Repeat("x", 6<<20)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", b.srv.URL+"/feeds/opml")
	resp, err := b.client.Do(req)
	must(t, err == nil && resp.Request.URL.Path == "/feeds/opml", "landed on %v %v", resp, err)
}
