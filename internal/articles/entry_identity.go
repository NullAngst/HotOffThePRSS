package articles

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/NullAngst/HotOffThePRSS/internal/casefold"
	"github.com/NullAngst/HotOffThePRSS/internal/feedparse"
	"github.com/NullAngst/HotOffThePRSS/internal/httpurl"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// The keys an article is remembered by. The primary key is the entry's id
// or link, unchanged from every earlier version so existing memory keeps
// matching. Aliases pair the title with the date or a cleaned-up link, so an
// article whose id changes on every download is still recognized.

const titleKeyLimit = 1000

// trackingParam lists query parameters that only track the click. Feeds
// without a stable guid often stamp a fresh value into every link. Add new
// ones here.
var trackingParam = regexp.MustCompile(`(?i)^(utm_[\pL\pN_]+|fbclid|gclid|gbraid|wbraid|dclid|msclkid|yclid|mc_cid|mc_eid|igshid|` +
	`_hsenc|_hsmi|mkt_tok|ref_src|cmpid|ocid|soc_src|soc_trk|__twitter_impression)$`)

// ShortHash is the first 24 hex digits of SHA-256.
func ShortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:24]
}

// EntryID is the entry's id, else its link, else its title.
func EntryID(e *feedparse.Entry) string {
	if e.ID != "" {
		return pyvalue.Strip(e.ID)
	}
	if e.Link != "" {
		return pyvalue.Strip(e.Link)
	}
	if t := pyvalue.Strip(e.Title); t != "" {
		return "title:" + t
	}
	return ""
}

// urlsplit is Python's urllib.parse.urlsplit, the parts normLink needs.
func urlsplit(s string) (netloc, path, query, fragment string) {
	s = strings.TrimLeftFunc(s, func(r rune) bool { return r <= ' ' })
	s = strings.TrimRightFunc(s, func(r rune) bool { return r <= ' ' })
	s = strings.NewReplacer("\t", "", "\r", "", "\n", "").Replace(s)
	if i := strings.Index(s, ":"); i > 0 && s[0] < 0x80 && unicode.IsLetter(rune(s[0])) {
		ok := true
		for _, c := range s[:i] {
			if !(c < 0x80 && (unicode.IsLetter(c) || unicode.IsDigit(c) || c == '+' || c == '-' || c == '.')) {
				ok = false
				break
			}
		}
		if ok {
			s = s[i+1:]
		}
	}
	if strings.HasPrefix(s, "//") {
		rest := s[2:]
		end := strings.IndexAny(rest, "/?#")
		if end < 0 {
			end = len(rest)
		}
		netloc, s = rest[:end], rest[end:]
	}
	if i := strings.Index(s, "#"); i >= 0 {
		s, fragment = s[:i], s[i+1:]
	}
	if i := strings.Index(s, "?"); i >= 0 {
		s, query = s[:i], s[i+1:]
	}
	return netloc, s, query, fragment
}

// hostPort is Python's SplitResult.hostname and .port; ok=false where
// Python raised ValueError.
func hostPort(netloc string) (host string, port int, ok bool) {
	hp := netloc
	if i := strings.LastIndex(hp, "@"); i >= 0 {
		hp = hp[i+1:]
	}
	portStr := ""
	if strings.HasPrefix(hp, "[") {
		end := strings.Index(hp, "]")
		if end < 0 {
			return "", 0, false
		}
		host = hp[1:end]
		if rest := hp[end+1:]; strings.HasPrefix(rest, ":") {
			portStr = rest[1:]
		}
	} else if h, p, found := strings.Cut(hp, ":"); found {
		host, portStr = h, p
	} else {
		host = hp
	}
	host = strings.ToLower(host)
	if portStr == "" {
		return host, 0, true
	}
	for _, c := range portStr {
		if c < '0' || c > '9' {
			return "", 0, false
		}
	}
	n, err := strconv.Atoi(portStr)
	if err != nil || n > 65535 {
		return "", 0, false
	}
	return host, n, true
}

// unquotePlus is Python's unquote(s.replace("+", " ")) with errors="replace".
func unquotePlus(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	if !strings.Contains(s, "%") {
		return s
	}
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			v, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b = append(b, byte(v))
			i += 2
			continue
		}
		b = append(b, s[i])
	}
	return strings.ToValidUTF8(string(b), "\uFFFD")
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// quotePlus is Python's quote_plus(s, safe="").
func quotePlus(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-' || c == '~':
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// normLink drops the scheme, www., trailing slashes and tracking parameters.
func normLink(link string) string {
	netloc, path, query, frag := urlsplit(pyvalue.Strip(link))
	host, port, ok := hostPort(netloc)
	if !ok {
		return ""
	}
	host = strings.TrimPrefix(host, "www.")
	if host == "" {
		return ""
	}
	var pairs [][2]string
	for _, piece := range strings.Split(query, "&") {
		if piece == "" {
			continue
		}
		k, v, _ := strings.Cut(piece, "=")
		k, v = unquotePlus(k), unquotePlus(v)
		if !trackingParam.MatchString(k) {
			pairs = append(pairs, [2]string{k, v})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	enc := make([]string, len(pairs))
	for i, p := range pairs {
		enc[i] = quotePlus(p[0]) + "=" + quotePlus(p[1])
	}
	portText := ""
	if port != 0 && port != 80 && port != 443 {
		portText = ":" + strconv.Itoa(port)
	}
	if frag != "" {
		frag = "#" + frag
	}
	path = strings.TrimRight(path, "/")
	if path == "" {
		path = "/"
	}
	return host + portText + path + "?" + strings.Join(enc, "&") + frag
}

// EntryAliases are an article's other keys. Two articles only share one
// when both the title and the date (or the link) match. The link alias is
// only used for entries without a guid of their own: a feed with guids may
// reuse one title and link for different items ("Deal of the day" pointing
// at the home page), and those must not collapse into one.
func EntryAliases(e *feedparse.Entry, published float64) []string {
	title := casefold.Fold(CleanText(e.Title, titleKeyLimit))
	if title == "" {
		return nil
	}
	var out []string
	if published != 0 {
		out = append(out, "~tp:"+ShortHash(title+"|"+strconv.FormatInt(int64(published), 10)))
	}
	if e.ID == "" && httpurl.IsHTTP(e.Link) {
		if norm := normLink(e.Link); norm != "" {
			out = append(out, "~lt:"+ShortHash(norm+"|"+title))
		}
	}
	return out
}
