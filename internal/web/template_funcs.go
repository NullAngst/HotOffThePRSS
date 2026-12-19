package web

import (
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"net/url"
	"strings"
	"unicode"

	"github.com/NullAngst/HotOffThePRSS/internal/durationtext"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// ts reads a timestamp from a float or a nullable float.
func ts(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case *float64:
		if x != nil {
			return *x
		}
	case int:
		return float64(x)
	case int64:
		return float64(x)
	}
	return 0
}

func text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case *string:
		if x != nil {
			return *x
		}
	}
	return ""
}

var funcs = template.FuncMap{
	"ago":   func(v any) string { return ago(ts(v), false) },
	"agoIn": func(v any) string { return ago(ts(v), true) },
	"iso":   func(v any) string { return iso(ts(v)) },
	"ts": func(v any) string {
		if t := ts(v); t != 0 {
			return jsonNumber(t)
		}
		return ""
	},
	"duration":  func(v any) string { return durationtext.Text(ts(v)) },
	"text":      text,
	"lower":     strings.ToLower,
	"join":      strings.Join,
	"roleName":  func(r string) string { return users.RoleNames[r] },
	"rank":      users.Rank,
	"canManage": func(a, b *users.User) bool { return users.CanManage(a, b) },
	"s": func(n int) string {
		if n == 1 {
			return ""
		}
		return "s"
	},
	"plural": plural,
	"json": func(v any) (string, error) {
		b, err := json.Marshal(v)
		return string(b), err
	},
	"dict": func(kv ...any) (map[string]any, error) {
		if len(kv)%2 != 0 {
			return nil, errors.New("dict needs pairs")
		}
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			k, _ := kv[i].(string)
			m[k] = kv[i+1]
		}
		return m, nil
	},
	"in": func(s string, list ...string) bool {
		for _, x := range list {
			if s == x {
				return true
			}
		}
		return false
	},
	"capitalize": func(s string) string {
		r := []rune(s)
		if len(r) == 0 {
			return s
		}
		return string(unicode.ToUpper(r[0])) + strings.ToLower(string(r[1:]))
	},
	"query": url.QueryEscape,
	"lines": func(l []string) string { return strings.Join(l, "\n") },
	"list":  func(v ...string) []string { return v },
}

func jsonNumber(f float64) string {
	b, _ := json.Marshal(f)
	return string(b)
}

func urlQueryEscape(s string) string { return url.QueryEscape(s) }

// loadTemplates parses each page with the base layout and the shared
// partials.
func loadTemplates(fsys fs.FS) (map[string]*template.Template, error) {
	shared := []string{"templates/base.html", "templates/_icons.html", "templates/_destination_row.html"}
	entries, err := fs.ReadDir(fsys, "templates")
	if err != nil {
		return nil, err
	}
	out := map[string]*template.Template{}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "_") || name == "base.html" || name == "auth_base.html" {
			continue
		}
		files := append([]string{}, shared...)
		src, err := fs.ReadFile(fsys, "templates/"+name)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(src), `{{template "auth" .}}`) || strings.Contains(string(src), `{{define "auth"}}`) {
			files = append(files, "templates/auth_base.html")
		}
		files = append(files, "templates/"+name)
		t, err := template.New(name).Funcs(funcs).ParseFS(fsys, files...)
		if err != nil {
			return nil, err
		}
		out[name] = t
	}
	return out, nil
}
