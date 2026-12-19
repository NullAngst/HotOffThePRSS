package web

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/fetch"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// The feed form's Preview and Send test buttons.

func readJSON(c *Ctx) map[string]any {
	var m map[string]any
	_ = json.NewDecoder(c.r.Body).Decode(&m)
	if m == nil {
		m = map[string]any{}
	}
	return m
}

func apiPreview(c *Ctx) {
	data := readJSON(c)
	u := trimmed(pyvalue.Str(data["url"]))
	if !httpurl.IsHTTP(u) {
		c.json(200, map[string]any{"ok": false, "error": "Enter an address starting with http:// or https://."})
		return
	}
	cookies := trimmed(pyvalue.Str(data["cookies"]))
	if cookies != "" && len(config.ParseCookies(cookies)) == 0 {
		c.json(200, map[string]any{"ok": false, "error": "The cookies could not be read. Paste them as name=value pairs."})
		return
	}
	ua := pyvalue.Cut(trimmed(pyvalue.Str(data["user_agent"])), maxUserAgentLen)
	c.json(200, fetch.PreviewFeed(u, cookies, ua))
}

func apiTestWebhook(c *Ctx) {
	data := readJSON(c)
	raw := map[string]any{}
	for _, k := range destFields {
		raw[k] = data[k]
	}
	d := destinations.Normalize(raw, "")
	if d == nil {
		c.json(200, map[string]any{"ok": false, "error": "Fill in the destination first."})
		return
	}
	if errs, _ := destinations.Validate(*d); len(errs) > 0 {
		c.json(200, map[string]any{"ok": false, "error": strings.Join(errs, " ")})
		return
	}
	label := d.Label
	if label == "" {
		label = "this channel"
	}
	res := destinations.SendArticle(*d, destinations.SampleArticle(label, c.user.Username), true)
	where := destinations.TypeName(*d) + " to " + destinations.Describe(*d)
	if res.OK {
		log.Printf("[web] Test %s sent by %s", where, c.user.Username)
		c.json(200, map[string]any{"ok": true, "error": nil})
		return
	}
	log.Printf("[web] Test %s failed: %s", where, res.Message)
	c.json(200, map[string]any{"ok": false, "error": res.Message})
}
