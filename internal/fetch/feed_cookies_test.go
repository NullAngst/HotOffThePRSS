package fetch

import (
	"net/http"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
)

type recorder struct{ cookie string }

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.cookie = req.Header.Get("Cookie")
	return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
}

// Pasted cookies are a sign-in. They go to the feed's own site only, and not
// unencrypted when the feed's address is https://.
func TestWhereCookiesAreSent(t *testing.T) {
	for _, c := range []struct {
		https bool
		url   string
		sent  bool
	}{
		{true, "https://forum.test/feed", true},
		{true, "https://www.forum.test/feed", true},
		{true, "http://forum.test/feed", false},
		{true, "https://other.test/feed", false},
		{true, "https://notforum.test/feed", false},
		{false, "http://forum.test/feed", true},
		{false, "https://forum.test/feed", true},
	} {
		rec := &recorder{}
		tr := &cookieTransport{base: rec, host: "forum.test", https: c.https, cookies: []config.Cookie{{Name: "session", Value: "s"}}}
		req, _ := http.NewRequest("GET", c.url, nil)
		_, _ = tr.RoundTrip(req)
		if (rec.cookie != "") != c.sent {
			t.Errorf("https feed %v, request to %s: sent %q", c.https, c.url, rec.cookie)
		}
	}
}
