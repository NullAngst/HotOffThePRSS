package web

import (
	"encoding/json"
	"errors"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
)

// templateHelp is the help text under every message template field.
var templateHelp = "Optional. Leave empty for the usual format. Placeholders: {title}, {link}, {summary}, {feed}, {published}. " +
	"On Discord, mentions such as <@&role id> or @everyone work only when written here."

// destTypesData is everything the destination rows need.
type destTypesData struct {
	Order  []string
	Fields []string
	Types  map[string]destinations.TypeInfo
	JSON   string
	Help   string
}

func destTypes() destTypesData {
	j, _ := json.Marshal(destinations.Types)
	return destTypesData{Order: destinations.TypeOrder, Fields: destinations.FieldOrder, Types: destinations.Types,
		JSON: string(j), Help: templateHelp}
}

func renderFeedForm(c *Ctx, f FormFeed, mode string, status int) {
	interval := f.UpdateInterval
	if interval == 0 {
		interval = config.DefaultInterval
	}
	every := f.DigestEvery
	if every == 0 {
		every = config.DefaultDigestEvery
	}
	after := f.AlertAfter
	if after == 0 {
		after = config.DefaultAlertAfter
	}
	iv, iu := intervalParts(interval)
	dv, du := hoursOrDays(every)
	av, au := hoursOrDays(after)
	noun := "feed"
	if f.IsDigest {
		noun = "digest"
	}
	c.render(status, "feed_form.html", map[string]any{"feed": f, "mode": mode, "noun": noun, "dest": destTypes(),
		"interval_value": iv, "interval_unit": iu, "digest_value": dv, "digest_unit": du, "alert_value": av, "alert_unit": au})
}

func (c *Ctx) flashAll(msgs []string, category string) {
	for _, m := range msgs {
		c.flash(category, m)
	}
}

func gone(c *Ctx) {
	if c.wantsJSON() {
		c.json(404, map[string]any{"ok": false, "error": "Feed not found"})
		return
	}
	c.flash("error", "That feed no longer exists.")
	c.redirect("/")
}

func addFeed(c *Ctx) {
	if c.r.Method != "POST" {
		cfg, err := config.Load(true)
		if err != nil {
			c.configError(err)
			return
		}
		blank := FormFeed{UpdateInterval: config.DefaultInterval, Active: true, AlertEnabled: true, AlertAfter: cfg.Alerts.DefaultAfter}
		if c.r.URL.Query().Get("mode") == "digest" {
			blank.IsDigest, blank.DigestEvery = true, config.DefaultDigestEvery
		}
		renderFeedForm(c, blank, "add", 200)
		return
	}
	fields, errs, warns := parseFeedForm(c.r.PostForm)
	if len(errs) > 0 {
		c.flashAll(errs, "error")
		renderFeedForm(c, FormFeed{Active: true, AlertEnabled: true}.applyFields(fields), "add", 400)
		return
	}
	if err := feeds.Add(fields); err != nil {
		c.fail(err)
		return
	}
	c.flashAll(warns, "warning")
	name, _ := fields["name"].(string)
	if fields["mode"] == "digest" {
		c.flash("success", "Added the "+name+" digest. The first check marks existing articles as seen; newer ones are collected and sent together.")
		c.redirect("/digests")
		return
	}
	c.flash("success", "Added "+name+". The first check marks existing articles as seen; only articles published after that are posted.")
	c.redirect("/")
}

func editFeed(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	f := cfg.FindFeed(c.r.PathValue("id"))
	if f == nil {
		gone(c)
		return
	}
	if c.r.Method != "POST" {
		renderFeedForm(c, formFeedOf(*f), "edit", 200)
		return
	}
	fields, errs, warns := parseFeedForm(c.r.PostForm)
	if len(errs) > 0 {
		c.flashAll(errs, "error")
		renderFeedForm(c, formFeedOf(*f).applyFields(fields), "edit", 400)
		return
	}
	ok, err := feeds.Edit(f.ID, fields)
	if err != nil {
		c.fail(err)
		return
	}
	if !ok {
		c.flash("error", "That feed was deleted while you were editing it.")
		c.redirect("/")
		return
	}
	c.flashAll(warns, "warning")
	name, _ := fields["name"].(string)
	c.flash("success", "Saved "+name+".")
	digest := f.IsDigest()
	if m, ok := fields["mode"].(string); ok {
		digest = m == "digest"
	}
	if digest {
		c.redirect("/digests")
	} else {
		c.redirect("/")
	}
}

func deleteFeed(c *Ctx) {
	removed, err := feeds.Delete(c.r.PathValue("id"))
	if err != nil {
		c.fail(err)
		return
	}
	if removed == nil {
		gone(c)
		return
	}
	c.flash("success", "Deleted "+removed.Name+".")
	c.redirect("/")
}

func togglePauseFeed(c *Ctx) {
	f, err := feeds.TogglePause(c.r.PathValue("id"))
	if err != nil {
		c.fail(err)
		return
	}
	if f == nil {
		gone(c)
		return
	}
	if c.wantsJSON() {
		c.json(200, map[string]any{"ok": true, "active": f.Active})
		return
	}
	verb := "Paused"
	if f.Active {
		verb = "Resumed"
	}
	c.flash("success", verb+" "+f.Name+".")
	c.redirect("/")
}

// forceCheckFeed queues a check for the scheduler instead of running it in
// the web request.
func forceCheckFeed(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	f := cfg.FindFeed(c.r.PathValue("id"))
	if f == nil {
		gone(c)
		return
	}
	if err := state.RequestForceCheck(f.ID); err != nil {
		c.fail(err)
		return
	}
	var warning any
	if s, err := state.CurrentSchedulerStatus(); err == nil && s.State != "up" {
		warning = "Queued, but the scheduler is not running, so nothing will happen until it starts."
	}
	if c.wantsJSON() {
		c.json(200, map[string]any{"ok": true, "warning": warning})
		return
	}
	if warning != nil {
		c.flash("warning", warning.(string))
	} else {
		c.flash("success", "Checking "+f.Name+" now.")
	}
	c.redirect("/")
}

func sendDigestNow(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	f := cfg.FindFeed(c.r.PathValue("id"))
	if f == nil || !f.IsDigest() {
		gone(c)
		return
	}
	if err := feeds.RequestDigestNow(f.ID); err != nil {
		c.fail(err)
		return
	}
	if c.wantsJSON() {
		c.json(200, map[string]any{"ok": true, "warning": nil})
		return
	}
	c.flash("success", "Sending the "+f.Name+" digest now.")
	c.redirect("/digests")
}

func adoptRedirect(c *Ctx) {
	newURL, err := feeds.AdoptRedirect(c.r.PathValue("id"), trimmed(c.form("source")))
	switch {
	case errors.Is(err, feeds.ErrNoFeed):
		gone(c)
	case errors.Is(err, feeds.ErrNoRedirect):
		c.flash("error", "There is no new address to switch to.")
		c.redirect("/")
	case err != nil:
		c.fail(err)
	default:
		c.flash("success", "Now using "+newURL+".")
		c.redirect("/")
	}
}
