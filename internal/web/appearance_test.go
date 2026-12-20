package web_test

import (
	"regexp"
	"strings"
	"testing"
)

func TestAppearancePanelAndScriptsAreServed(t *testing.T) {
	b := signedIn(t)
	st, page := b.get("/settings")
	must(t, st == 200 && strings.Contains(page, `id="appearance" hidden`), "Appearance panel missing, or shown without JavaScript")
	for _, v := range []string{`name="palette" value="verdigris"`, `name="palette" value="standard"`,
		`name="theme" value="system"`, `name="theme" value="light"`, `name="theme" value="dark"`} {
		must(t, strings.Contains(page, v), "missing choice %s", v)
	}
	src := regexp.MustCompile(`/static/js/theme_picker\.js\?v=[^"]+`).FindString(page)
	must(t, src != "", "theme_picker.js not loaded by the page")
	st, js := b.get(src)
	must(t, st == 200 && strings.Contains(js, "initThemePicker"), "theme_picker.js not served: %d", st)
	_, css := b.get(regexp.MustCompile(`/static/app\.css\?v=[^"]+`).FindString(page))
	for _, sel := range []string{`:root[data-palette="standard"] {`, `:root[data-palette="standard"][data-theme="dark"] {`,
		`:root[data-palette="standard"]:not([data-theme="light"]) {`} {
		must(t, strings.Contains(css, sel), "app.css lacks %s", sel)
	}
}
