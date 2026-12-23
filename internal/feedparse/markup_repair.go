package feedparse

import (
	"regexp"
	"strings"
)

// Feeds put together by hand or by an old plugin carry markup an XML parser
// gives up on: a bare "<" in a title, an attribute without quotes, two
// dashes in a comment. Everything after that point would be missing.
// repairMarkup fixes those three, and is only used after a normal parse
// broke off.

var (
	tagRE = regexp.MustCompile(`^<(/?[\pL_:][^\s<>/="']*)((?:\s+[^\s<>/="']+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'<>]+))?)*)\s*(/?)>`)
	// attrRE matches one attribute inside what tagRE accepted.
	attrRE = regexp.MustCompile(`([^\s<>/="']+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'<>]+)))?`)
	attrTo = strings.NewReplacer("<", "&lt;", `"`, "&quot;")
)

func repairTag(m []string) string {
	name, attrs, end := m[1], m[2], m[3]
	// In <a href=/x/> the slash belongs to the unquoted value.
	if end == "" && strings.HasSuffix(attrs, "/") {
		attrs, end = strings.TrimSuffix(attrs, "/"), "/"
	}
	var b strings.Builder
	b.WriteString("<" + name)
	for _, a := range attrRE.FindAllStringSubmatch(attrs, -1) {
		b.WriteString(" " + a[1] + `="` + attrTo.Replace(a[2]+a[3]+a[4]) + `"`)
	}
	b.WriteString(end + ">")
	return b.String()
}

func repairMarkup(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	// through copies s up to and including end; false when there is no end.
	through := func(end string) bool {
		i := strings.Index(s, end)
		if i < 0 {
			return false
		}
		b.WriteString(s[:i+len(end)])
		s = s[i+len(end):]
		return true
	}
	for {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i:]
		switch {
		case strings.HasPrefix(s, "<![CDATA["):
			if !through("]]>") {
				return b.String()
			}
		case strings.HasPrefix(s, "<!--"):
			end := strings.Index(s, "-->")
			if end < 0 {
				return b.String()
			}
			s = s[end+3:]
		case strings.HasPrefix(s, "<?") || strings.HasPrefix(s, "<!"):
			if !through(">") {
				return b.String()
			}
		default:
			if m := tagRE.FindStringSubmatch(s); m != nil {
				b.WriteString(repairTag(m))
				s = s[len(m[0]):]
				continue
			}
			b.WriteString("&lt;")
			s = s[1:]
		}
	}
}
