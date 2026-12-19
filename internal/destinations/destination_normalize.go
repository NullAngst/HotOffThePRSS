package destinations

import (
	"net/url"
	"strings"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// TemplateMax is the longest message template kept.
const TemplateMax = 2000

// guessType gives a destination saved before types existed its type.
func guessType(raw string) string {
	u, err := url.Parse(raw)
	if err == nil && strings.ToLower(u.Hostname()) == "hooks.slack.com" {
		return "slack"
	}
	return "discord"
}

// Normalize cleans one destination from config.json or a form. raw is a
// plain address or a map. Returns nil when nothing usable was entered.
func Normalize(raw any, fallbackLabel string) *Destination {
	var m map[string]any
	switch x := raw.(type) {
	case string:
		m = map[string]any{"url": x}
	case map[string]any:
		m = x
	default:
		return nil
	}
	u := pyvalue.Strip(pyvalue.Str(m["url"]))
	t := strings.ToLower(pyvalue.Strip(pyvalue.Str(m["type"])))
	info, ok := Types[t]
	if !ok {
		t = guessType(u)
		info = Types[t]
	}
	label := pyvalue.Str(m["label"])
	if label == "" {
		label = fallbackLabel
	}
	d := &Destination{Type: t, Label: pyvalue.Strip(label)}
	if _, ok := info.Fields["url"]; ok {
		d.URL = u
	}
	if _, ok := info.Fields["target"]; ok {
		d.Target = pyvalue.Strip(pyvalue.Str(m["target"]))
	}
	if _, ok := info.Fields["token"]; ok {
		d.Token = pyvalue.Strip(pyvalue.Str(m["token"]))
	}
	any := false
	for f := range info.Fields {
		if d.Field(f) != "" {
			any = true
		}
	}
	if !any {
		return nil
	}
	tpl := strings.ReplaceAll(pyvalue.Str(m["template"]), "\r\n", "\n")
	d.Template = pyvalue.Cut(pyvalue.Strip(tpl), TemplateMax)
	return d
}

// AsMap is the destination as a map, for normalizing a typed value again.
func (d Destination) AsMap() map[string]any {
	m := map[string]any{"type": d.Type, "label": d.Label, "url": d.URL}
	if d.Target != "" {
		m["target"] = d.Target
	}
	if d.Token != "" {
		m["token"] = d.Token
	}
	if d.Template != "" {
		m["template"] = d.Template
	}
	return m
}
