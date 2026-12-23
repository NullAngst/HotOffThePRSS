package fetch

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/feedparse"
)

// Download limits.
const (
	FeedTimeout     = 20 * time.Second // wall clock for one download
	connectTimeout  = 10 * time.Second
	feedMaxBytes    = 15 * 1024 * 1024
	loginSniffBytes = 200000
	accept          = "application/rss+xml, application/atom+xml, application/xml;q=0.9, */*;q=0.5"
)

var transport = &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	DialContext:           (&net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}).DialContext,
	TLSHandshakeTimeout:   connectTimeout,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          64,
	MaxIdleConnsPerHost:   4,
	IdleConnTimeout:       90 * time.Second,
	ExpectContinueTimeout: time.Second,
}

// Result is the outcome of one download.
type Result struct {
	Status       *int
	Error        string
	RedirectedTo string
	RedirectCode int
	NotModified  bool
	Parsed       *feedparse.Feed
	Etag         string
	Modified     string
}

type hop struct {
	status int
	from   *url.URL
	loc    string
}

// permanentRedirect: only an unbroken run of 301/308 hops from the
// requested address counts. A 302 or 307 is temporary by definition;
// adopting its target would point the feed at an address the site may stop
// using.
func permanentRedirect(hops []hop) (string, int) {
	target, code := "", 0
	for _, h := range hops {
		if (h.status != 301 && h.status != 308) || h.loc == "" {
			break
		}
		ref, err := url.Parse(h.loc)
		if err != nil {
			break
		}
		target = h.from.ResolveReference(ref).String()
		if code == 0 {
			code = h.status
		}
	}
	return target, code
}

func looksLikeLogin(body []byte, finalURL string) bool {
	head := strings.ToLower(strings.ToValidUTF8(string(body[:min(len(body), loginSniffBytes)]), ""))
	return strings.Contains(head, `type="password"`) || strings.Contains(head, "type='password'") ||
		strings.Contains(strings.ToLower(finalURL), "/login")
}

func httpError(code int, cookies bool) string {
	msg := fmt.Sprintf("HTTP %d", code)
	if code == 401 || code == 403 {
		if cookies {
			msg += "; the site refused access, so the cookies may have expired"
		} else {
			msg += "; if this feed needs a login, add cookies under Access"
		}
	}
	return msg
}

func notAFeed(body []byte, finalURL string, cookies bool) string {
	if looksLikeLogin(body, finalURL) {
		if cookies {
			return "The site returned a login page instead of the feed. The cookies may have expired or been signed out."
		}
		return "The site returned a login page instead of the feed. It probably needs cookies from a signed-in browser (see the feed's Access settings)."
	}
	return "Not an RSS or Atom feed (the address returned a web page or other content)"
}

func requestError(err error, timeout time.Duration) string {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return fmt.Sprintf("Timed out after %ds", int(timeout.Seconds()))
	}
	var certErr *tls.CertificateVerificationError
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var recErr tls.RecordHeaderError
	if errors.As(err, &certErr) || errors.As(err, &unknownAuth) || errors.As(err, &hostErr) ||
		errors.As(err, &recErr) || strings.Contains(err.Error(), "tls:") {
		return "TLS/SSL error"
	}
	var dnsErr *net.DNSError
	var opErr *net.OpError
	if errors.As(err, &dnsErr) || errors.As(err, &opErr) {
		return "Could not connect"
	}
	var uerr *url.Error
	if errors.As(err, &uerr) {
		return fmt.Sprintf("Request failed (%s)", uerr.Op)
	}
	return "Download failed"
}

// Options are the per-feed settings for a download.
type Options struct {
	Etag      string
	Modified  string
	Timeout   time.Duration
	Cookies   string
	UserAgent string
}

// FetchFeed downloads and parses one address.
func FetchFeed(rawURL string, o Options) Result {
	timeout := o.Timeout
	if timeout == 0 {
		timeout = FeedTimeout
	}
	var out Result
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		out.Error = "Request failed (InvalidURL)"
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		out.Error = "Request failed (InvalidURL)"
		return out
	}
	ua := o.UserAgent
	if ua == "" {
		ua = DefaultUserAgent(time.Now())
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", accept)
	if o.Etag != "" {
		req.Header.Set("If-None-Match", o.Etag)
	}
	if o.Modified != "" {
		req.Header.Set("If-Modified-Since", o.Modified)
	}
	pasted := config.ParseCookies(o.Cookies)
	jar, _ := cookiejar.New(nil)
	var hops []hop
	client := &http.Client{
		Transport: &cookieTransport{base: transport, host: strings.ToLower(u.Hostname()), https: u.Scheme == "https", cookies: pasted},
		Jar:       jar,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 30 {
				return errors.New("too many redirects")
			}
			if resp := r.Response; resp != nil {
				hops = append(hops, hop{resp.StatusCode, resp.Request.URL, resp.Header.Get("Location")})
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		out.Error = requestError(err, timeout)
		return out
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	out.Status = &status
	if moved, code := permanentRedirect(hops); moved != "" && strings.TrimRight(moved, "/") != strings.TrimRight(rawURL, "/") {
		out.RedirectedTo, out.RedirectCode = moved, code
	}
	if status == 304 {
		out.NotModified = true
		return out
	}
	if status < 200 || status >= 300 {
		out.Error = httpError(status, o.Cookies != "")
		return out
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, feedMaxBytes+1))
	if err != nil {
		out.Error = requestError(err, timeout)
		return out
	}
	if len(body) > feedMaxBytes {
		out.Error = fmt.Sprintf("Feed is larger than %d MB", feedMaxBytes/(1024*1024))
		return out
	}
	out.Etag = resp.Header.Get("ETag")
	out.Modified = resp.Header.Get("Last-Modified")
	parsed, err := feedparse.Parse(body, resp.Header.Get("Content-Type"))
	// An HTML page parses into an empty feed; an empty version means it was
	// not RSS, Atom or RDF at all.
	if err != nil || (len(parsed.Entries) == 0 && parsed.Version == "") {
		out.Error = notAFeed(body, resp.Request.URL.String(), o.Cookies != "")
		return out
	}
	out.Parsed = parsed
	return out
}
