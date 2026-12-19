package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

// The session lives in a signed cookie, like Flask's: nothing is stored on
// the server. The signature is HMAC-SHA256 with secret.key from the data
// folder, so sessions survive restarts. Sessions from the Python version use
// another format and are simply treated as signed out.

const (
	sessionCookie = "prss_session"
	sessionDays   = 30
)

// Flash is a one-time message shown on the next page.
type Flash struct {
	Category string `json:"c"`
	Message  string `json:"m"`
}

// Session is everything the cookie carries.
type Session struct {
	UserID       string  `json:"uid,omitempty"`
	Epoch        int     `json:"ep,omitempty"`
	MFA          bool    `json:"mfa,omitempty"`
	CSRF         string  `json:"csrf,omitempty"`
	PendingUID   string  `json:"puid,omitempty"`
	PendingEpoch int     `json:"pep,omitempty"`
	PendingAt    float64 `json:"pat,omitempty"`
	PendingTries int     `json:"ptr,omitempty"`
	PendingNext  string  `json:"pnx,omitempty"`
	TOTPSetup    string  `json:"tset,omitempty"`
	Flashes      []Flash `json:"fl,omitempty"`
	Issued       int64   `json:"iat,omitempty"`
}

// Clear signs out and forgets everything, as Flask's session.clear() did.
func (s *Session) Clear() { *s = Session{} }

func (s *Session) empty() bool {
	return s.UserID == "" && s.CSRF == "" && s.PendingUID == "" && s.TOTPSetup == "" && len(s.Flashes) == 0
}

func sign(key []byte, payload string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func readSession(r *http.Request, key []byte) Session {
	var s Session
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return s
	}
	payload, mac, ok := strings.Cut(c.Value, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(sign(key, payload))) {
		return s
	}
	b, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return Session{}
	}
	if s.Issued != 0 && time.Since(time.Unix(s.Issued, 0)) > sessionDays*24*time.Hour {
		return Session{}
	}
	return s
}

func secureCookies() bool { return os.Getenv("PRSS_SECURE_COOKIES") == "1" }

func writeSession(w http.ResponseWriter, s *Session, key []byte) {
	if s.empty() {
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
			Secure: secureCookies(), SameSite: http.SameSiteLaxMode})
		return
	}
	s.Issued = time.Now().Unix()
	b, _ := json.Marshal(s)
	payload := base64.RawURLEncoding.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: payload + "." + sign(key, payload), Path: "/",
		MaxAge: sessionDays * 86400, HttpOnly: true, Secure: secureCookies(), SameSite: http.SameSiteLaxMode})
}
