package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/testsite"
	"github.com/NullAngst/HotOffThePRSS/internal/web"
)

var csrfRE = regexp.MustCompile(`name="csrf-token" content="([^"]+)"`)

type browser struct {
	t      *testing.T
	srv    *httptest.Server
	client *http.Client
	csrf   string
}

func start(t *testing.T) *browser {
	t.Helper()
	storage.CloseDB()
	storage.SetDataDir(t.TempDir())
	t.Cleanup(storage.CloseDB)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
	s, err := web.New()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, srv: srv, client: &http.Client{Jar: jar}}
}

func cookieJar() (http.CookieJar, error) { return cookiejar.New(nil) }

func itoa(n int) string { return strconv.Itoa(n) }

func (b *browser) get(path string) (int, string) {
	b.t.Helper()
	resp, err := b.client.Get(b.srv.URL + path)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if m := csrfRE.FindSubmatch(body); m != nil {
		b.csrf = string(m[1])
	}
	return resp.StatusCode, string(body)
}

func (b *browser) post(path string, form url.Values) (int, string) {
	b.t.Helper()
	form.Set("csrf_token", b.csrf)
	resp, err := b.client.PostForm(b.srv.URL+path, form)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if m := csrfRE.FindSubmatch(body); m != nil {
		b.csrf = string(m[1])
	}
	return resp.StatusCode, string(body)
}

func (b *browser) api(path string, payload any) map[string]any {
	b.t.Helper()
	j, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", b.srv.URL+path, strings.NewReader(string(j)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "fetch")
	req.Header.Set("X-CSRF-Token", b.csrf)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func must(t *testing.T, cond bool, msg string, args ...any) {
	t.Helper()
	if !cond {
		t.Fatalf(msg, args...)
	}
}

func signedIn(t *testing.T) *browser {
	b := start(t)
	code, body := b.get("/")
	must(t, code == 200 && strings.Contains(body, "Create the owner account"), "first visit should show setup, got %d", code)
	code, body = b.post("/setup", url.Values{"username": {"owner"}, "password": {"owner-pass"}, "confirm": {"owner-pass"}})
	must(t, code == 200 && strings.Contains(body, "Owner account created"), "setup failed: %d %s", code, body)
	code, body = b.post("/login", url.Values{"username": {"owner"}, "password": {"owner-pass"}})
	must(t, code == 200 && strings.Contains(body, "No feeds yet"), "sign-in failed: %d", code)
	return b
}

func TestEveryPageRenders(t *testing.T) {
	b := signedIn(t)
	site := testsite.New()
	defer site.Close()
	site.Feed("/f", func() []testsite.Item { return []testsite.Item{{GUID: "1", Title: "Hello", Link: "https://ex.test/1"}} })

	code, body := b.post("/add", url.Values{"url": {site.URL("/f")}, "name": {"Test feed"}, "interval_value": {"5"},
		"interval_unit": {"minutes"}, "active": {"true"}, "mode": {"instant"}, "dest_type": {"webhook"},
		"dest_label": {"hook"}, "dest_url": {site.URL("/hook")}, "dest_target": {""}, "dest_token": {""},
		"dest_template": {""}, "alert_enabled": {"true"}, "alert_after_value": {"24"}, "alert_after_unit": {"hours"},
		"filter_include": {""}, "filter_exclude": {"sponsored"}})
	must(t, code == 200 && strings.Contains(body, "Added Test feed"), "add feed: %d", code)
	id := regexp.MustCompile(`href="/edit/([^"]+)"`).FindStringSubmatch(body)
	must(t, id != nil, "no edit link on the dashboard")

	for _, p := range []string{"/", "/digests", "/add", "/add?mode=digest", "/edit/" + id[1], "/feeds/bulk", "/alerts",
		"/settings", "/settings/two-factor", "/settings/users/add", "/backup-restore", "/feeds/opml"} {
		code, body := b.get(p)
		must(t, code == 200, "%s: %d %s", p, code, body)
		must(t, strings.Contains(body, "</html>"), "%s: page cut short", p)
	}
	code, body = b.get("/api/status?board=feeds")
	must(t, code == 200 && strings.Contains(body, `"label":"Waiting for first check"`), "api/status: %s", body)

	res := b.api("/api/preview", map[string]any{"url": site.URL("/f")})
	must(t, res["ok"] == true && res["count"] == float64(1), "preview: %v", res)
	res = b.api("/api/test-webhook", map[string]any{"type": "webhook", "url": site.URL("/hook")})
	must(t, res["ok"] == true, "test webhook: %v", res)
	must(t, len(site.Posts("/hook")) == 1, "the test message did not arrive")

	code, body = b.get("/feeds/opml/export")
	must(t, code == 200 && strings.Contains(body, site.URL("/f")), "opml export: %s", body)
	code, body = b.get("/backup/download")
	must(t, code == 200 && strings.Contains(body, `"FEEDS"`), "config backup: %s", body)
}

func TestCSRFAndSignInRequired(t *testing.T) {
	b := signedIn(t)
	b.csrf = "wrong"
	code, body := b.post("/add", url.Values{"url": {"http://x.test/"}})
	must(t, code == 200 && strings.Contains(body, "That form expired"), "a bad CSRF token was accepted")
	b.csrf = "wrong"
	res := b.api("/api/reorder", map[string]any{"order": []string{}})
	must(t, res["ok"] == false, "a bad CSRF token was accepted by the API")

	other := &http.Client{}
	resp, _ := other.Get(b.srv.URL + "/settings")
	must(t, resp.Request.URL.Path == "/login", "a signed-out visit was not sent to sign-in")
	req, _ := http.NewRequest("GET", b.srv.URL+"/api/status", nil)
	req.Header.Set("X-Requested-With", "fetch")
	resp, _ = other.Do(req)
	must(t, resp.StatusCode == 401, "the API answered a signed-out request with %d", resp.StatusCode)
}

func TestHealthz(t *testing.T) {
	b := start(t)
	resp, _ := http.Get(b.srv.URL + "/healthz")
	must(t, resp.StatusCode == 503, "healthy without a scheduler")
	must(t, resp.Header.Get("Set-Cookie") == "", "/healthz set a cookie")
}

func TestStaticFilesAreCached(t *testing.T) {
	b := start(t)
	_, page := b.get("/setup")
	v := regexp.MustCompile(`app\.css\?v=([0-9a-f]+)`).FindStringSubmatch(page)
	must(t, v != nil, "no versioned stylesheet link")
	req, _ := http.NewRequest("GET", b.srv.URL+"/static/app.css?v="+v[1], nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, _ := http.DefaultTransport.RoundTrip(req)
	must(t, resp.StatusCode == 200, "static: %d", resp.StatusCode)
	must(t, strings.Contains(resp.Header.Get("Cache-Control"), "immutable"), "versioned file not immutable")
	must(t, resp.Header.Get("Content-Encoding") == "gzip", "stylesheet not compressed")
	must(t, resp.Header.Get("Set-Cookie") == "", "static file set a cookie")
}
