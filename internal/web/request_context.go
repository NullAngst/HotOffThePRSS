package web

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Ctx is one request: who is asking, their session, and helpers that write
// the answer. The session cookie is written just before the answer, so
// every change a handler makes to it is kept.
type Ctx struct {
	s        *Server
	w        http.ResponseWriter
	r        *http.Request
	sess     Session
	user     *users.User
	users    []*users.User
	endpoint string
	written  bool
	noCookie bool
}

func (c *Ctx) form(name string) string { return c.r.PostFormValue(name) }

func (c *Ctx) formList(name string) []string {
	if c.r.PostForm == nil {
		return nil
	}
	return c.r.PostForm[name]
}

// wantsJSON: requests made by the page's own scripts get JSON, not redirects.
func (c *Ctx) wantsJSON() bool { return c.r.Header.Get("X-Requested-With") == "fetch" }

func trustProxy() bool { return os.Getenv("PRSS_TRUST_PROXY") == "1" }

// remoteAddr is the client's address. Behind your own reverse proxy
// (PRSS_TRUST_PROXY=1) it is the last X-Forwarded-For entry, which is the
// one that proxy added.
func (c *Ctx) remoteAddr() string {
	if trustProxy() {
		if xff := c.r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(c.r.RemoteAddr)
	if err != nil {
		return c.r.RemoteAddr
	}
	return host
}

func (c *Ctx) host() string {
	if trustProxy() {
		if h := c.r.Header.Get("X-Forwarded-Host"); h != "" {
			return strings.TrimSpace(strings.Split(h, ",")[0])
		}
	}
	return c.r.Host
}

func (c *Ctx) flash(category, msg string) {
	c.sess.Flashes = append(c.sess.Flashes, Flash{category, msg})
}

func (c *Ctx) csrfToken() string {
	if c.sess.CSRF == "" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		c.sess.CSRF = base64.RawURLEncoding.EncodeToString(b)
	}
	return c.sess.CSRF
}

func (c *Ctx) header() http.Header { return c.w.Header() }

// finish writes the session cookie, then the body, gzip-compressed when it
// is text, large enough and the browser accepts it.
func (c *Ctx) finish(status int, contentType string, body []byte) {
	if c.written {
		return
	}
	c.written = true
	h := c.w.Header()
	if !c.noCookie {
		writeSession(c.w, &c.sess, c.s.key)
	}
	h.Set("Content-Type", contentType)
	h.Add("Vary", "Accept-Encoding")
	if status == 200 && len(body) >= gzipMin && compressible(contentType) && acceptsGzip(c.r) && c.r.Method != "HEAD" {
		body = gzipBytes(body)
		h.Set("Content-Encoding", "gzip")
	}
	c.w.WriteHeader(status)
	if c.r.Method != "HEAD" {
		c.w.Write(body)
	}
}

func (c *Ctx) redirect(to string) {
	if c.written {
		return
	}
	c.header().Set("Location", to)
	c.finish(http.StatusFound, "text/html; charset=utf-8", nil)
}

func (c *Ctx) json(status int, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	c.finish(status, "application/json", buf.Bytes())
}

// download sends a file to save, never compressed.
func (c *Ctx) download(name, contentType string, body []byte) {
	c.header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	c.written = true
	if !c.noCookie {
		writeSession(c.w, &c.sess, c.s.key)
	}
	c.header().Set("Content-Type", contentType)
	c.w.WriteHeader(200)
	c.w.Write(body)
}

// configError handles a damaged config.json: nothing is changed.
func (c *Ctx) configError(err error) {
	msg := "config.json can not be read (" + err.Error() + "). Nothing was changed. Fix the file or restore a backup."
	if c.wantsJSON() {
		c.json(503, map[string]any{"ok": false, "error": msg})
		return
	}
	c.flash("error", msg)
	if c.user != nil && users.Rank(c.user.Role) >= 2 {
		c.redirect("/backup-restore")
		return
	}
	c.redirect("/")
}

// fail answers an unexpected error.
func (c *Ctx) fail(err error) {
	var cfgErr *config.Error
	if errors.As(err, &cfgErr) {
		c.configError(err)
		return
	}
	var ae *users.ActionError
	if errors.As(err, &ae) {
		if c.wantsJSON() {
			c.json(400, map[string]any{"ok": false, "error": ae.Msg})
			return
		}
		c.flash("error", ae.Msg)
		c.redirect(c.sameSiteReferrer("/"))
		return
	}
	log.Printf("[web] %s %s failed: %v", c.r.Method, c.r.URL.Path, err)
	if c.wantsJSON() {
		c.json(500, map[string]any{"ok": false, "error": "Something went wrong; the details are in the log."})
		return
	}
	c.flash("error", "Something went wrong; the details are in the log.")
	c.redirect("/")
}

// requireRole turns away a role that is too low. Returns true when allowed.
func (c *Ctx) requireRole(minimum string) bool {
	if users.Rank(c.user.Role) >= users.Rank(minimum) {
		return true
	}
	if c.wantsJSON() {
		c.json(403, map[string]any{"ok": false, "error": "Your role does not allow that action."})
		return false
	}
	c.flash("error", "Your role does not allow that action.")
	c.redirect("/")
	return false
}

// safeNext allows only same-site paths. "//host" and "/\host" are read by
// browsers as another site, and anything with a scheme or host is refused.
func safeNext(target string) string {
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") || strings.Contains(target, `\`) {
		return ""
	}
	for _, ch := range target {
		if ch < 32 {
			return ""
		}
	}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return ""
	}
	return target
}

func (c *Ctx) sameSiteReferrer(fallback string) string {
	u, err := url.Parse(c.r.Referer())
	if err == nil && u.Host != "" && u.Host == c.host() {
		p := u.Path
		if u.RawQuery != "" {
			p += "?" + u.RawQuery
		}
		if s := safeNext(p); s != "" {
			return s
		}
	}
	return fallback
}
