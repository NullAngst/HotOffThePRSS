package config

import (
	"encoding/json"
	"strings"
)

// Cookie is one name=value pair for a feed behind a login.
type Cookie struct{ Name, Value string }

var cookieAttributes = map[string]bool{"path": true, "domain": true, "expires": true, "max-age": true,
	"secure": true, "httponly": true, "samesite": true}

// dedupe: the last value wins, the first position is kept.
func dedupe(pairs []Cookie) []Cookie {
	pos := map[string]int{}
	var out []Cookie
	for _, c := range pairs {
		if i, ok := pos[c.Name]; ok {
			out[i] = c
			continue
		}
		pos[c.Name] = len(out)
		out = append(out, c)
	}
	return out
}

// ParseCookies reads what a person pastes: a Cookie header ("a=1; b=2",
// optionally prefixed "Cookie:"), one name=value per line, a Netscape
// cookies.txt export, or a cookie-editor JSON export. Values are kept exactly
// as pasted, since that is how the browser sends them.
func ParseCookies(text string) []Cookie {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if strings.HasPrefix(text, "[") {
		var list []map[string]any
		if json.Unmarshal([]byte(text), &list) == nil {
			var out []Cookie
			for _, c := range list {
				name, _ := c["name"].(string)
				if name == "" {
					continue
				}
				val := ""
				if v, ok := c["value"]; ok && v != nil {
					if s, ok := v.(string); ok {
						val = s
					} else {
						b, _ := json.Marshal(v)
						val = string(b)
					}
				}
				out = append(out, Cookie{strings.TrimSpace(name), val})
			}
			return dedupe(out)
		}
	}
	var out []Cookie
	for _, line := range splitLines(text) {
		line = strings.TrimSpace(line)
		if line == "" || (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "#HttpOnly_")) {
			continue
		}
		if cols := strings.Split(line, "\t"); len(cols) == 7 { // Netscape cookies.txt
			out = append(out, Cookie{strings.TrimSpace(cols[5]), strings.TrimSpace(cols[6])})
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "cookie:") {
			line = line[7:]
		}
		for _, part := range strings.Split(line, ";") {
			name, value, ok := strings.Cut(part, "=")
			name = strings.TrimSpace(name)
			if ok && name != "" && !cookieAttributes[strings.ToLower(name)] {
				out = append(out, Cookie{name, strings.TrimSpace(value)})
			}
		}
	}
	return dedupe(out)
}
