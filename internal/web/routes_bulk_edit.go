package web

import (
	"net/url"
	"sort"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
)

// Edit all: the interval and active state of many feeds at once.

type bulkFeed struct {
	ID, Name, Host, IntervalText string
	Active                       bool
	Interval                     int
}

type intervalGroup struct {
	Seconds int
	Text    string
	Count   int
}

func renderBulk(c *Ctx, cfg *config.Config, form url.Values, status int) {
	var list []bulkFeed
	counts := map[int]int{}
	for _, f := range cfg.Feeds {
		list = append(list, bulkFeed{f.ID, f.Name, httpurl.Host(f.URL), humanInterval(f.UpdateInterval), f.Active, f.UpdateInterval})
		counts[f.UpdateInterval]++
	}
	var groups []intervalGroup
	for sec, n := range counts {
		groups = append(groups, intervalGroup{sec, humanInterval(sec), n})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Seconds < groups[j].Seconds })
	selected := map[string]bool{}
	value, unit := intervalParts(config.DefaultInterval)
	change, status2 := true, "keep"
	if form != nil {
		for _, id := range form["feed_id"] {
			selected[id] = true
		}
		if v := form.Get("interval_value"); v != "" {
			value = v
		}
		if _, ok := intervalUnits[form.Get("interval_unit")]; ok {
			unit = form.Get("interval_unit")
		}
		change, status2 = form.Get("change_interval") == "true", form.Get("status")
	} else {
		for _, f := range list {
			selected[f.ID] = true
		}
	}
	c.render(status, "bulk_edit.html", map[string]any{"feeds": list, "groups": groups, "selected": selected,
		"interval_value": value, "interval_unit": unit, "change_interval": change, "status": status2})
}

func bulkEdit(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	if len(cfg.Feeds) == 0 {
		c.flash("warning", "There are no feeds to edit yet.")
		c.redirect("/")
		return
	}
	if c.r.Method != "POST" {
		renderBulk(c, cfg, nil, 200)
		return
	}
	form := c.r.PostForm
	ids := map[string]bool{}
	for _, id := range form["feed_id"] {
		ids[id] = true
	}
	status := form.Get("status")
	if status != "active" && status != "paused" {
		status = "keep"
	}
	interval := 0
	if form.Get("change_interval") == "true" {
		interval = parseInterval(form)
	}
	var errs []string
	if len(ids) == 0 {
		errs = append(errs, "Select at least one feed.")
	}
	if form.Get("change_interval") == "true" {
		if p := intervalProblem(interval); p != "" {
			errs = append(errs, p)
		}
	} else if status == "keep" {
		errs = append(errs, "Choose something to change.")
	}
	if len(errs) > 0 {
		c.flashAll(errs, "error")
		renderBulk(c, cfg, form, 400)
		return
	}
	var active *bool
	if status != "keep" {
		a := status == "active"
		active = &a
	}
	changed, err := feeds.BulkUpdate(ids, interval, active)
	if err != nil {
		c.fail(err)
		return
	}
	var parts []string
	if interval != 0 {
		parts = append(parts, "checked "+humanInterval(interval))
	}
	if status != "keep" {
		parts = append(parts, status)
	}
	noun := "feeds"
	if len(ids) == 1 {
		noun = "feed"
	}
	c.flash("success", "Updated "+itoa(changed)+" of "+itoa(len(ids))+" selected "+noun+": now "+strings.Join(parts, " and ")+".")
	c.redirect("/")
}
