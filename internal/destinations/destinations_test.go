package destinations_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
)

func TestRateLimitDoesNotWaitAfterTheLastAttempt(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(429)
		w.Write([]byte(`{"retry_after": 0.2}`))
	}))
	defer srv.Close()
	start := time.Now()
	res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL}, destinations.Article{Title: "x"}, true)
	if res.OK || res.Message != "Still rate limited after retries" || calls.Load() != 2 {
		t.Fatalf("%+v after %d calls", res, calls.Load())
	}
	if time.Since(start) > 600*time.Millisecond {
		t.Fatalf("waited %s after the last attempt", time.Since(start))
	}
}

func TestSlackRetriesWithoutARefusedImage(t *testing.T) {
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		bodies = append(bodies, m)
		if len(bodies) == 1 {
			w.WriteHeader(400)
			w.Write([]byte("invalid_blocks"))
			return
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	res := destinations.SendArticle(destinations.Destination{Type: "slack", URL: srv.URL},
		destinations.Article{Title: "T", Image: "https://x.test/i.png", FeedName: "F"}, false)
	if !res.OK || len(bodies) != 2 {
		t.Fatalf("%+v, %d requests", res, len(bodies))
	}
	first := bodies[0]["blocks"].([]any)[0].(map[string]any)
	second := bodies[1]["blocks"].([]any)[0].(map[string]any)
	if first["accessory"] == nil || second["accessory"] != nil {
		t.Fatal("the retry still carried the image")
	}
}

func TestDiscordKeyMatchesTheDiscordOnlyVersions(t *testing.T) {
	// sha256 of the address, first 32 hex digits: what every version stored.
	d := destinations.Destination{Type: "discord", URL: "https://discord.com/api/webhooks/1/abc"}
	if destinations.Key(d) != destinations.URLKey(d.URL) || len(destinations.Key(d)) != 32 {
		t.Fatal(destinations.Key(d))
	}
}

func TestUncertainAndPermanentFailures(t *testing.T) {
	codes := map[int]destinations.Result{
		404: {Message: "Rejected (404) gone; check the address and token"},
		400: {Message: "Refused the post (400) bad", Permanent: true},
		504: {Message: "Server error (504)", Uncertain: true},
	}
	for code, want := range codes {
		c := code
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(c)
			msg := map[int]string{404: "gone", 400: "bad", 504: ""}[c]
			json.NewEncoder(w).Encode(map[string]string{"message": msg})
		}))
		got := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL}, destinations.Article{Title: "x"}, true)
		srv.Close()
		if got != want {
			t.Errorf("%d: got %+v, want %+v", code, got, want)
		}
	}
}

func TestNoAnswerIsUncertainButRefusedConnectionIsNot(t *testing.T) {
	old := destinations.HTTPTimeout
	destinations.HTTPTimeout = 200 * time.Millisecond
	defer func() { destinations.HTTPTimeout = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer srv.Close()
	res := destinations.SendArticle(destinations.Destination{Type: "webhook", URL: srv.URL}, destinations.Article{Title: "x"}, true)
	if !res.Uncertain {
		t.Fatalf("a post with no answer must count as maybe sent: %+v", res)
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	addr := closed.URL
	closed.Close()
	res = destinations.SendArticle(destinations.Destination{Type: "webhook", URL: addr}, destinations.Article{Title: "x"}, true)
	if res.Uncertain || res.OK {
		t.Fatalf("a refused connection can not have been delivered: %+v", res)
	}
}
