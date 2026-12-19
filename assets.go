// Package hotofftheprss holds the files built into the binary: the page
// templates and the static files (CSS, JS, icon). Everything else lives in
// internal/, one feature per file, and the program starts in cmd/prss.
package hotofftheprss

import "embed"

// Templates are the HTML pages, rendered by internal/web.
//
//go:embed all:templates
var Templates embed.FS

// Static holds app.css, the scripts and the icon, served under /static/.
//
//go:embed static
var Static embed.FS
