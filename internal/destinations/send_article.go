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
}

var services = map[string]service{
	"discord":    {sendDiscord, sendDiscordText, sendDiscordDigest, discordDigestLine, discordDigestMax, NoMentions},
	"slack":      {sendSlack, sendSlackText, sendSlackDigest, slackDigestLine, slackDigestMax, slackEscape},
	"mattermost": {sendMattermost, sendMattermostText, sendMattermostDigest, markdownDigestLine, mattermostDigestMax, NoMentions},
	"matrix":     {sendMatrix, sendMatrixText, sendMatrixDigest, matrixDigestLine, matrixDigestMax, nil},
	"telegram":   {sendTelegram, sendTelegramText, sendTelegramDigest, telegramDigestLine, telegramDigestMax, nil},
	"ntfy":       {sendNtfy, sendNtfyText, sendNtfyDigest, markdownDigestLine, ntfyDigestMax, nil},
	"gotify":     {sendGotify, sendGotifyText, sendGotifyDigest, markdownDigestLine, gotifyDigestMax, nil},
	"webhook":    {sendWebhook, sendWebhookText, sendWebhookDigest, webhookDigestLine, webhookDigestMax, nil},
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
		return svc.sendText(d, RenderTemplate(d.Template, a, svc.textEscape), a, quick)
	}
	return svc.send(d, a, quick)
}

// DigestFormat is the line format and character budget per part.
func DigestFormat(d Destination) (func(DigestItem) string, int) {
	svc := services[d.Type]
	return svc.digestLine, svc.digestBudget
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
