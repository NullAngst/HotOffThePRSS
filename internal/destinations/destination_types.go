// Package destinations sends articles and digests to chat services, one file
// per service, plus what every service shares: the destination format in
// config.json, validation, identity and HTTP handling.
package destinations

import "encoding/json"

// Destination is one entry of a feed's "webhooks" list in config.json.
// Only the fields a type uses are kept, and target, token and template are
// left out when empty, the same shape the Python versions wrote.
type Destination struct {
	Type     string `json:"type"`
	Label    string `json:"label"`
	URL      string `json:"url"`
	Target   string `json:"target,omitempty"`
	Token    string `json:"token,omitempty"`
	Template string `json:"template,omitempty"`
}

// Field returns url, target or token by name.
func (d Destination) Field(name string) string {
	switch name {
	case "url":
		return d.URL
	case "target":
		return d.Target
	case "token":
		return d.Token
	}
	return ""
}

// FieldSpec describes one input of a destination type on the forms.
type FieldSpec struct {
	Label       string
	Placeholder string
	Required    bool
}

// MarshalJSON writes [label, placeholder, required], the shape the form
// scripts read from data-dest-types.
func (f FieldSpec) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{f.Label, f.Placeholder, f.Required})
}

// TypeInfo is one service: its name, help text and which of url, target and
// token it uses. The form and the validator both read it, so a new service
// needs an entry here plus a send_<service>.go file registered in
// send_article.go.
type TypeInfo struct {
	Name   string               `json:"name"`
	Help   string               `json:"help"`
	Fields map[string]FieldSpec `json:"fields"`
}

// TypeOrder is the order services appear in the form's menu.
var TypeOrder = []string{"discord", "slack", "mattermost", "matrix", "telegram", "ntfy", "gotify", "webhook"}

// FieldOrder is the order the inputs appear in.
var FieldOrder = []string{"url", "target", "token"}

// Types lists every service.
var Types = map[string]TypeInfo{
	"discord": {
		Name:   "Discord",
		Help:   "Channel settings, Integrations, Webhooks, New Webhook, Copy Webhook URL.",
		Fields: map[string]FieldSpec{"url": {"Webhook URL", "https://discord.com/api/webhooks/…", true}},
	},
	"slack": {
		Name:   "Slack",
		Help:   "Create a Slack app with Incoming Webhooks turned on, add a webhook to a channel, and copy its URL.",
		Fields: map[string]FieldSpec{"url": {"Webhook URL", "https://hooks.slack.com/services/…", true}},
	},
	"mattermost": {
		Name:   "Mattermost",
		Help:   "Integrations, Incoming Webhooks, Add Incoming Webhook. Rocket.Chat incoming webhooks also work with this type.",
		Fields: map[string]FieldSpec{"url": {"Webhook URL", "https://chat.example.com/hooks/…", true}},
	},
	"matrix": {
		Name: "Matrix",
		Help: "Use a separate bot account that has joined the room. Its access token is under Settings, Help & About, Advanced in Element. Room aliases (#room:server) and room IDs (!id:server) both work.",
		Fields: map[string]FieldSpec{
			"url":    {"Homeserver", "https://matrix.org", true},
			"target": {"Room", "#news:matrix.org or !abc123:matrix.org", true},
			"token":  {"Access token", "syt_…", true},
		},
	},
	"telegram": {
		Name: "Telegram",
		Help: "Create a bot with @BotFather and add it to the group or channel (as an admin for channels). Chat IDs look like -1001234567890; public channels can use @channelname.",
		Fields: map[string]FieldSpec{
			"token":  {"Bot token", "123456789:AA…", true},
			"target": {"Chat ID", "-1001234567890 or @channelname", true},
		},
	},
	"ntfy": {
		Name: "ntfy",
		Help: "The full topic address on ntfy.sh or your own server. An access token is only needed for protected topics.",
		Fields: map[string]FieldSpec{
			"url":   {"Topic URL", "https://ntfy.sh/your-topic", true},
			"token": {"Access token (optional)", "tk_…", false},
		},
	},
	"gotify": {
		Name: "Gotify",
		Help: "Create an application in Gotify and use its token.",
		Fields: map[string]FieldSpec{
			"url":   {"Server", "https://gotify.example.com", true},
			"token": {"Application token", "A1b2C3…", true},
		},
	},
	"webhook": {
		Name:   "Generic webhook",
		Help:   "Posts a JSON object (feed, title, link, summary, published, image) to any URL. Useful for n8n, Node-RED or Home Assistant.",
		Fields: map[string]FieldSpec{"url": {"URL", "https://example.com/hook", true}},
	},
}

// Idempotent services drop a repeated send of the same message on their
// own. Only these are retried after a request that got no answer.
var Idempotent = map[string]bool{"matrix": true}

// TypeName is the service's display name.
func TypeName(d Destination) string {
	return Types[d.Type].Name
}

// DisplayLabel is the destination's label, or its service name.
func DisplayLabel(d Destination) string {
	if d.Label != "" {
		return d.Label
	}
	return TypeName(d)
}
