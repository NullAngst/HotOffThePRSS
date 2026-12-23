package destinations

import "fmt"

// service is one chat service: its built-in format, template sender,
// digest sender and digest line format.
type service struct {
	send         func(Destination, Article, bool) Result
	sendText     func(Destination, string, Article, bool) Result
	sendDigest   func(Destination, Digest, bool) Result
	digestLine   func(DigestItem) string
	digestBudget int
	textEscape   func(string) string // applied to article values in templates
	linkEscape   func(string) string // the same for {link}, which has to stay a working address
	measure      Measure             // what digestBudget counts
}

var services = map[string]service{
	"discord":    {sendDiscord, sendDiscordText, sendDiscordDigest, discordDigestLine, discordDigestMax, NoMentions, linkNoMentions, Characters},
	"slack":      {sendSlack, sendSlackText, sendSlackDigest, slackDigestLine, slackDigestMax, slackEscape, slackEscape, Characters},
	"mattermost": {sendMattermost, sendMattermostText, sendMattermostDigest, markdownDigestLine, mattermostDigestMax, NoMentions, linkNoMentions, Characters},
	"matrix":     {sendMatrix, sendMatrixText, sendMatrixDigest, matrixDigestLine, matrixDigestMax, nil, nil, Bytes},
	"telegram":   {sendTelegram, sendTelegramText, sendTelegramDigest, telegramDigestLine, telegramDigestMax, nil, nil, Characters},
	"ntfy":       {sendNtfy, sendNtfyText, sendNtfyDigest, markdownDigestLine, ntfyDigestMax, nil, nil, Bytes},
	"gotify":     {sendGotify, sendGotifyText, sendGotifyDigest, markdownDigestLine, gotifyDigestMax, nil, nil, Characters},
	"webhook":    {sendWebhook, sendWebhookText, sendWebhookDigest, webhookDigestLine, webhookDigestMax, nil, nil, Characters},
}

// SendArticle delivers one article. quick limits waiting on rate limits, for
// Send test. A destination with a template sends the rendered template.
func SendArticle(d Destination, a Article, quick bool) (res Result) {
	svc, ok := services[d.Type]
	if !ok {
		return Result{Message: fmt.Sprintf("Unknown destination type %q", d.Type)}
	}
	defer func() {
		if r := recover(); r != nil { // a formatting bug must not kill the check
			res = Result{Message: "Could not build the message"}
		}
	}()
	if d.Template != "" {
		text := RenderTemplate(d.Template, a, svc.textEscape, svc.linkEscape)
		// "{summary}" comes out empty for an article without one, and chat
		// services refuse an empty message. A webhook's receiver does not.
		if text != "" || d.Type == "webhook" {
			return svc.sendText(d, text, a, quick)
		}
	}
	return svc.send(d, a, quick)
}

// DigestFormat is the line format, the size budget per part, and how the
// service measures it.
func DigestFormat(d Destination) (func(DigestItem) string, int, Measure) {
	svc := services[d.Type]
	return svc.digestLine, svc.digestBudget, svc.measure
}

// SendDigestPart delivers one part of a digest.
func SendDigestPart(d Destination, dg Digest, quick bool) (res Result) {
	svc, ok := services[d.Type]
	if !ok {
		return Result{Message: fmt.Sprintf("Unknown destination type %q", d.Type)}
	}
	defer func() {
		if r := recover(); r != nil {
			res = Result{Message: "Could not build the digest"}
		}
	}()
	return svc.sendDigest(d, dg, quick)
}

// OverrideDigestBudget sets a service's digest part size and returns a
// function that restores it. For tests, which need small parts.
func OverrideDigestBudget(serviceType string, budget int) func() {
	svc := services[serviceType]
	old := svc.digestBudget
	svc.digestBudget = budget
	services[serviceType] = svc
	return func() {
		svc.digestBudget = old
		services[serviceType] = svc
	}
}
