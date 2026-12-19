package web

import (
	"errors"
	"io"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

const maxOPMLBytes = 2 << 20

type opmlDest struct{ Key, Label, Type, Masked string }

func opmlPage(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	var dests []opmlDest
	for _, k := range feeds.KnownDestinations(cfg) {
		dests = append(dests, opmlDest{k.Key, destinations.DisplayLabel(k.Dest), destinations.TypeName(k.Dest),
			destinations.Describe(k.Dest)})
	}
	v, u := intervalParts(config.DefaultInterval)
	c.render(200, "opml.html", map[string]any{"feed_count": len(cfg.Feeds), "destinations": dests,
		"interval_value": v, "interval_unit": u, "max_import": feeds.MaxImport})
}

func exportOPML(c *Ctx) {
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	b, err := feeds.ExportOPML(cfg)
	if err != nil {
		c.fail(err)
		return
	}
	c.download("hotofftheprss_feeds.opml", "text/x-opml", b)
}

func importOPML(c *Ctx) {
	f, hdr, err := c.r.FormFile("opml_file")
	if err != nil || hdr.Filename == "" {
		c.flash("error", "Choose an OPML file first.")
		c.redirect("/feeds/opml")
		return
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, maxOPMLBytes+1))
	if len(data) > maxOPMLBytes {
		c.flash("error", "That file is larger than 2 MB.")
		c.redirect("/feeds/opml")
		return
	}
	interval := parseInterval(c.r.PostForm)
	if p := intervalProblem(interval); p != "" {
		c.flash("error", p)
		c.redirect("/feeds/opml")
		return
	}
	found, err := feeds.ParseOPML(data)
	var ae *users.ActionError
	if errors.As(err, &ae) {
		c.flash("error", ae.Msg)
		c.redirect("/feeds/opml")
		return
	}
	if len(found) == 0 {
		c.flash("error", "That file has no feed addresses in it.")
		c.redirect("/feeds/opml")
		return
	}
	// Destinations come from this server's config by key, never from the
	// form, so no secret travels through the browser.
	cfg, err := config.Load(true)
	if err != nil {
		c.configError(err)
		return
	}
	known := map[string]destinations.Destination{}
	for _, k := range feeds.KnownDestinations(cfg) {
		known[k.Key] = k.Dest
	}
	var chosen []destinations.Destination
	for _, k := range c.formList("dest_key") {
		if d, ok := known[k]; ok {
			chosen = append(chosen, d)
		}
	}
	digest := c.form("as_digest") == "true"
	added, skipped, err := feeds.ImportFeeds(found, chosen, max(interval, config.MinInterval), c.form("active") == "true", digest)
	if err != nil {
		c.fail(err)
		return
	}
	msg := "Imported " + plural(added, "feed") + "."
	if skipped > 0 {
		verb := "are"
		if skipped == 1 {
			verb = "is"
		}
		msg += " Skipped " + itoa(skipped) + " that " + verb + " already here or over the " + itoa(feeds.MaxImport) + " limit."
	}
	if added > 0 && len(chosen) == 0 {
		msg += " They have no destination yet: edit them, or use Edit all."
	}
	if added > 0 {
		c.flash("success", msg)
	} else {
		c.flash("warning", msg)
	}
	if digest {
		c.redirect("/digests")
	} else {
		c.redirect("/")
	}
}
