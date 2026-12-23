// Package web is the dashboard: pages, the live status JSON, sign-in and
// account management. Routes never touch files or the database directly;
// they call the feeds, users, state and config packages.
package web

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	hotofftheprss "github.com/NullAngst/HotOffThePRSS"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// maxUploadMB limits backup and OPML uploads.
const maxUploadMB = 5

// Server is the web UI.
type Server struct {
	key          []byte
	pages        map[string]*template.Template
	static       map[string]*staticFile
	assetVersion string
	mux          *http.ServeMux
	accessLog    bool
}

// New builds the web UI. The data folder must be initialized first.
func New() (*Server, error) {
	key, err := storage.SecretKey()
	if err != nil {
		return nil, err
	}
	s := &Server{key: key, mux: http.NewServeMux(), accessLog: os.Getenv("PRSS_ACCESS_LOG") != "0"}
	staticFS, _ := fs.Sub(hotofftheprss.Static, "static")
	if s.static, s.assetVersion, err = loadStatic(staticFS); err != nil {
		return nil, err
	}
	if s.pages, err = loadTemplates(hotofftheprss.Templates); err != nil {
		return nil, err
	}
	s.routes()
	return s, nil
}

// endpoint names a route, for the navigation and for which checks apply.
type endpoint struct {
	name   string
	public bool // reachable without signing in
	bare   bool // static files and /healthz: no session, no user lookup
}

func (s *Server) handle(pattern string, ep endpoint, h func(*Ctx)) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		s.serve(w, r, ep, h)
	})
}

// serve runs the checks every request goes through, in order: who is
// asking, the CSRF check, then sign-in required.
func (s *Server) serve(w http.ResponseWriter, r *http.Request, ep endpoint, h func(*Ctx)) {
	c := &Ctx{s: s, w: w, r: r, endpoint: ep.name, noCookie: ep.bare}
	if ep.bare {
		h(c)
		return
	}
	c.sess = readSession(r, s.key)
	list, err := users.Load(true)
	if err != nil {
		// Never fall back to "no users": that would open first-time setup
		// to anyone and let them write a new Owner over the damaged file.
		log.Printf("[web] user.json is unreadable (%v); sign-in is disabled until it is fixed", err)
		c.render(503, "users_error.html", nil)
		return
	}
	c.users = list
	if uid := c.sess.UserID; uid != "" {
		u := users.Find(list, uid)
		// Sessions carry the user's epoch; changing a password or 2FA bumps
		// it and signs out every other session. An account with 2FA also
		// needs a session that passed the second step.
		if u != nil && c.sess.Epoch == u.SessionEpoch && (u.TOTPSecret == "" || c.sess.MFA) {
			c.user = u
		} else {
			c.sess.Clear()
		}
	}
	if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadMB<<20)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			err = r.ParseMultipartForm(maxUploadMB << 20)
		} else {
			err = r.ParseForm()
		}
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			c.tooLarge()
			return
		}
		if !c.csrfOK() {
			return
		}
	}
	if !ep.public {
		if len(c.users) == 0 {
			c.redirect("/setup")
			return
		}
		if c.user == nil {
			if c.wantsJSON() {
				c.json(401, map[string]any{"ok": false, "error": "Signed out"})
				return
			}
			c.redirect("/login?next=" + urlQueryEscape(r.URL.Path))
			return
		}
	}
	h(c)
}

func (c *Ctx) tooLarge() {
	msg := "That upload is larger than " + itoa(maxUploadMB) + " MB."
	if c.wantsJSON() {
		c.json(413, map[string]any{"ok": false, "error": msg})
		return
	}
	c.flash("error", msg)
	c.redirect(c.sameSiteReferrer("/"))
}

// ServeHTTP adds the security headers and the access log around the routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; "+
		"form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	if !s.accessLog {
		s.mux.ServeHTTP(w, r)
		return
	}
	rec := &statusRecorder{ResponseWriter: w, status: 200}
	s.mux.ServeHTTP(rec, r)
	addr := r.RemoteAddr
	if i := strings.LastIndex(addr, ":"); i > 0 {
		addr = strings.Trim(addr[:i], "[]")
	}
	log.Printf("[web] %s \"%s %s\" %d %d %dms", addr, r.Method, r.URL.RequestURI(), rec.status, rec.size,
		time.Since(start).Milliseconds())
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	size   int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.size += n
	return n, err
}

// Page is what every template gets.
type Page struct {
	CSRF         string
	User         *users.User
	Endpoint     string
	AlertCount   int
	AssetVersion string
	Flashes      []Flash
	Sched        *state.SchedulerStatus
	D            map[string]any
}

func (c *Ctx) render(status int, name string, data map[string]any) {
	t := c.s.pages[name]
	if t == nil {
		c.fail(errors.New("no template " + name))
		return
	}
	p := Page{CSRF: c.csrfToken(), User: c.user, Endpoint: c.endpoint, AssetVersion: c.s.assetVersion,
		Flashes: c.sess.Flashes, D: data}
	if p.D == nil {
		p.D = map[string]any{}
	}
	if sched, ok := p.D["sched"].(state.SchedulerStatus); ok {
		p.Sched = &sched
	}
	if c.user != nil {
		p.AlertCount = state.CurrentAlertCount()
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", p); err != nil {
		log.Printf("[web] rendering %s failed: %v", name, err)
		c.finish(500, "text/plain; charset=utf-8", []byte("The page could not be rendered; the details are in the log."))
		return
	}
	c.sess.Flashes = nil
	c.finish(status, "text/html; charset=utf-8", buf.Bytes())
}
