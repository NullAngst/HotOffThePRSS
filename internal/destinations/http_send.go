package destinations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Result is the outcome of one delivery.
//
// Permanent: the service refused this content, so retrying the same message
// can never work and the article counts as handled.
// Uncertain: the request went out but no answer came back, so the post may
// have gone through.
type Result struct {
	OK        bool
	Message   string
	Permanent bool
	Uncertain bool
}

// UserAgent is sent with every post.
const UserAgent = "HotOffThePRSS (self-hosted RSS relay)"

// Timeouts and rate-limit handling. Variables so tests can shorten them.
var (
	HTTPTimeout         = 15 * time.Second
	ConnectTimeout      = 10 * time.Second
	maxRateLimitRetries = 4
	maxRateLimitWait    = 30 * time.Second
	// Send test runs inside a web request, so it gives up on rate limits early.
	quickRetries       = 2
	quickRateLimitWait = 5 * time.Second
)

var (
	clientMu     sync.Mutex
	cachedClient *http.Client
	cachedFor    [2]time.Duration
)

// httpClient is shared by every send, rebuilt only when a test changes the
// timeouts. ResponseHeaderTimeout limits the wait for an answer once the
// request is written, like the per-read timeout of the Python version.
func httpClient() *http.Client {
	clientMu.Lock()
	defer clientMu.Unlock()
	want := [2]time.Duration{HTTPTimeout, ConnectTimeout}
	if cachedClient == nil || cachedFor != want {
		cachedClient = &http.Client{CheckRedirect: checkRedirect, Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: ConnectTimeout, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout:   ConnectTimeout,
			ResponseHeaderTimeout: HTTPTimeout,
			MaxIdleConnsPerHost:   4,
			IdleConnTimeout:       60 * time.Second,
		}}
		cachedFor = want
	}
	return cachedClient
}

// errorDetail pulls a short reason out of an error reply.
func errorDetail(body []byte) string {
	var j map[string]any
	if json.Unmarshal(body, &j) != nil {
		var any any
		if json.Unmarshal(body, &any) == nil {
			return ""
		}
		return cut(strings.TrimSpace(string(body)), 120)
	}
	for _, k := range []string{"message", "error", "description", "errorDescription"} {
		if v, ok := j[k]; ok && v != nil && v != "" && v != false {
			return cut(fmt.Sprint(v), 120)
		}
	}
	return ""
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// retryAfter reads how long a rate-limited service wants us to wait.
func retryAfter(body []byte, h http.Header) float64 {
	var j map[string]any
	if json.Unmarshal(body, &j) == nil {
		if v, ok := number(j["retry_after"]); ok {
			return v // Discord, seconds
		}
		if v, ok := number(j["retry_after_ms"]); ok {
			return v / 1000 // Matrix
		}
		if p, ok := j["parameters"].(map[string]any); ok {
			if v, ok := number(p["retry_after"]); ok {
				return v // Telegram
			}
		}
	}
	if v, err := strconv.ParseFloat(h.Get("Retry-After"), 64); err == nil {
		return v
	}
	return 2
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	}
	return 0, false
}

// pauseForBucket waits when Discord says the next request would be limited.
func pauseForBucket(h http.Header) {
	if h.Get("X-RateLimit-Remaining") != "0" {
		return
	}
	seconds, err := strconv.ParseFloat(h.Get("X-RateLimit-Reset-After"), 64)
	if err != nil {
		seconds = 1
	}
	wait(time.Duration(min(seconds, 10) * float64(time.Second)))
}

func classify(status int, body []byte, configErrors []string) Result {
	detail := errorDetail(body)
	msg := func(prefix string) string {
		return strings.TrimSpace(fmt.Sprintf("%s (%d) %s", prefix, status, detail))
	}
	switch {
	case status == 401 || status == 403 || status == 404 || status == 410:
		return Result{Message: msg("Rejected") + "; check the address and token"}
	case status == 408: // the server never got the whole request
		return Result{Message: msg("The service timed out")}
	case status >= 400 && status < 500:
		low := strings.ToLower(detail)
		for _, p := range configErrors {
			if strings.Contains(low, p) {
				return Result{Message: msg("Rejected")}
			}
		}
		return Result{Message: msg("Refused the post"), Permanent: true}
	}
	// A gateway timeout means a proxy gave up waiting for the service, which
	// may still have processed the post.
	return Result{Message: fmt.Sprintf("Server error (%d)", status), Uncertain: status == 504}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// request describes one call to a service.
type request struct {
	Method       string
	URL          string
	JSON         any
	Headers      map[string]string
	ConfigErrors []string // phrases in an error reply that mean a setup problem
	Quick        bool
}

// send makes one request with rate-limit handling and decides whether a
// failure is permanent, worth retrying, or uncertain.
//
// Address, permission and token problems are not permanent: the article stays
// queued and goes out once the destination is fixed. Whether the request left
// this machine is tracked exactly: if it was never fully written, the post
// can not have arrived and is safe to retry.
func send(r request) Result {
	body, err := marshal(r.JSON)
	if err != nil {
		return Result{Message: "Could not build the message"}
	}
	attempts, maxWait := maxRateLimitRetries, maxRateLimitWait
	if r.Quick {
		attempts, maxWait = quickRetries, quickRateLimitWait
	}
	for attempt := 0; attempt < attempts; attempt++ {
		var wrote atomic.Bool
		trace := &httptrace.ClientTrace{WroteRequest: func(i httptrace.WroteRequestInfo) {
			if i.Err == nil {
				wrote.Store(true)
			}
		}}
		ctx, cancel := context.WithTimeout(context.Background(), ConnectTimeout+HTTPTimeout)
		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), r.Method, r.URL, bytes.NewReader(body))
		if err != nil {
			cancel()
			return Result{Message: "Could not reach the service"}
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Content-Type", "application/json")
		for k, v := range r.Headers {
			req.Header.Set(k, v)
		}
		resp, err := httpClient().Do(req)
		if err != nil {
			cancel()
			switch {
			case !wrote.Load() && isTimeout(err):
				return Result{Message: "Could not connect to the service in time"}
			case !wrote.Load():
				return Result{Message: "Could not reach the service"}
			case isTimeout(err):
				return Result{Message: "The service took too long to answer", Uncertain: true}
			}
			return Result{Message: "The connection dropped before the service answered", Uncertain: true}
		}
		reply, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		cancel()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			pauseForBucket(resp.Header)
			return Result{OK: true, Message: "Sent"}
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			return redirected(resp)
		}
		if resp.StatusCode != 429 {
			return classify(resp.StatusCode, reply, r.ConfigErrors)
		}
		// Waiting after the last attempt only held up the destination's queue.
		if attempt+1 < attempts {
			asked := time.Duration(max(retryAfter(reply, resp.Header), 0.5) * float64(time.Second))
			if !wait(min(asked, maxWait)) {
				return Result{Message: "Rate limited when the program was stopped"}
			}
		}
	}
	return Result{Message: "Still rate limited after retries"}
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
