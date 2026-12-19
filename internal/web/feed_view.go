package web

import (
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
)

// FeedView is what the dashboard shows about a feed. The HTML page and the
// live JSON updates both use it, so they can never disagree.
type FeedView struct {
	ID              string   `json:"id"`
	Active          bool     `json:"active"`
	Status          string   `json:"status"`
	Label           string   `json:"label"`
	Attention       bool     `json:"attention"`
	Failures        int64    `json:"failures"`
	Error           *string  `json:"error"`
	RedirectedTo    *string  `json:"redirected_to"`
	LastChecked     *float64 `json:"last_checked"`
	NextCheck       *float64 `json:"next_check"`
	LastSuccess     *float64 `json:"last_success"`
	LastPostStatus  *string  `json:"last_post_status"`
	LastPostTime    *float64 `json:"last_post_time"`
	LastPostOK      *int64   `json:"last_post_ok"`
	DeliveryFailing bool     `json:"delivery_failing"`
	Digest          bool     `json:"digest"`
	DigestWaiting   int      `json:"digest_waiting"`
	DigestNext      *float64 `json:"digest_next"`
}

// SourceView is one address of a feed on the full page.
type SourceView struct {
	URL          string
	Error        string
	Failures     int64
	RedirectedTo string
	LastSuccess  float64
	Checked      bool
}

// HookView is one destination on the full page.
type HookView struct {
	Label    string
	Type     string
	Masked   string
	Template bool
}

// FeedRow is FeedView plus what only the full page needs.
type FeedRow struct {
	FeedView
	Sources      []SourceView
	SearchURLs   string
	Name         string
	URL          string
	Host         string
	Interval     int
	IntervalText string
	Cookies      bool
	Filtered     bool
	AlertEnabled bool
	AlertAfter   int
	DigestText   string
	Hooks        []HookView
	Order        int
}

func statusOf(f config.Feed, st state.FeedState) (string, string) {
	switch {
	case !f.Active:
		return "paused", "Paused"
	case st.CheckingSince != nil:
		return "checking", "Checking"
	case st.ForceRequested != nil:
		return "queued", "Queued"
	case st.LastChecked == nil:
		return "pending", "Waiting for first check"
	case st.Error != nil && *st.Error != "":
		return "error", *st.Error
	case st.RedirectedTo != nil && *st.RedirectedTo != "":
		code := "redirect"
		if st.RedirectCode != nil {
			code = itoa(int(*st.RedirectCode))
		}
		return "redirected", "Moved (" + code + ")"
	}
	return "ok", "Healthy"
}

func optFloat(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}

func newFeedView(f config.Feed, st state.FeedState, waiting int) FeedView {
	status, label := statusOf(f, st)
	failing := st.LastPostOK != nil && *st.LastPostOK == 0 && st.LastPostStatus != nil && *st.LastPostStatus != ""
	v := FeedView{ID: f.ID, Active: f.Active, Status: status, Label: label,
		Attention: status == "error" || status == "redirected" || (f.Active && failing),
		Failures:  st.Failures, Error: st.Error, RedirectedTo: st.RedirectedTo, LastChecked: st.LastChecked,
		LastSuccess: st.LastSuccess, LastPostStatus: st.LastPostStatus, LastPostTime: st.LastPostTime,
		LastPostOK: st.LastPostOK, DeliveryFailing: failing, Digest: f.IsDigest(), DigestWaiting: waiting}
	if f.Active && st.LastChecked != nil {
		v.NextCheck = optFloat(*st.LastChecked + float64(f.UpdateInterval))
	}
	if f.IsDigest() && st.LastDigest != nil {
		v.DigestNext = optFloat(config.NextDigestTime(f, *st.LastDigest))
	}
	return v
}

func digestText(f config.Feed) string {
	every := f.DigestEvery
	if every == 0 {
		every = 86400
	}
	s := "Digest every " + strings.TrimPrefix(humanInterval(every), "every ")
	if f.DigestAt != "" {
		tz := f.DigestTZ
		if tz == "" {
			tz = "UTC"
		}
		s += " at " + f.DigestAt + " (" + tz + ")"
	}
	return s
}

func newFeedRow(f config.Feed, st state.FeedState, sources map[string]state.SourceState, waiting, order int) FeedRow {
	r := FeedRow{FeedView: newFeedView(f, st, waiting), Name: f.Name, URL: f.URL, Host: httpurl.Host(f.URL),
		Interval: f.UpdateInterval, IntervalText: humanInterval(f.UpdateInterval), Cookies: f.Cookies != "",
		Filtered: f.Filters != nil, AlertEnabled: f.AlertEnabled, AlertAfter: f.AlertAfter, Order: order}
	urls := f.URLs()
	r.SearchURLs = strings.ToLower(strings.Join(urls, " "))
	for _, u := range urls {
		s := sources[u]
		sv := SourceView{URL: u, Failures: s.Failures, Checked: s.LastChecked != nil}
		if s.Error != nil {
			sv.Error = *s.Error
		}
		if s.RedirectedTo != nil {
			sv.RedirectedTo = *s.RedirectedTo
		}
		if s.LastSuccess != nil {
			sv.LastSuccess = *s.LastSuccess
		}
		r.Sources = append(r.Sources, sv)
	}
	if f.IsDigest() {
		r.DigestText = digestText(f)
	}
	for _, h := range f.Webhooks {
		r.Hooks = append(r.Hooks, HookView{Label: h.Label, Type: destinations.TypeName(h), Masked: destinations.Describe(h),
			Template: h.Template != ""})
	}
	return r
}

// FeedCounts are the numbers on the dashboard's filter chips.
type FeedCounts struct{ All, OK, Attention, Paused int }

func feedCounts(rows []FeedRow) FeedCounts {
	c := FeedCounts{All: len(rows)}
	for _, r := range rows {
		if r.Active && !r.Attention {
			c.OK++
		}
		if r.Attention {
			c.Attention++
		}
		if !r.Active {
			c.Paused++
		}
	}
	return c
}

// HookNames are the destination labels, or "Unlabeled".
func (r FeedRow) HookNames() string {
	var names []string
	for _, h := range r.Hooks {
		if h.Label != "" {
			names = append(names, h.Label)
		}
	}
	if len(names) == 0 {
		return "Unlabeled"
	}
	return strings.Join(names, ", ")
}
