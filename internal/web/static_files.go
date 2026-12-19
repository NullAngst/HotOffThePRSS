package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"sort"
	"strings"
)

// staticFile is one embedded file, with its compressed form ready.
type staticFile struct {
	data  []byte
	gz    []byte
	ctype string
	etag  string
}

// loadStatic reads every static file and computes the asset version: a
// short hash of all of them. Templates add it to CSS and JS links, so
// browsers fetch new files after an update instead of a cached copy.
func loadStatic(fsys fs.FS) (map[string]*staticFile, string, error) {
	files := map[string]*staticFile{}
	var names []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		names = append(names, p)
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	sort.Strings(names)
	all := sha256.New()
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, "", err
		}
		all.Write([]byte(n))
		all.Write(b)
		sum := sha256.Sum256(b)
		ctype := mime.TypeByExtension(path.Ext(n))
		switch path.Ext(n) {
		case ".js":
			ctype = "text/javascript; charset=utf-8"
		case ".css":
			ctype = "text/css; charset=utf-8"
		case ".svg":
			ctype = "image/svg+xml"
		}
		f := &staticFile{data: b, ctype: ctype, etag: `"` + hex.EncodeToString(sum[:8]) + `"`}
		if compressible(ctype) && len(b) >= gzipMin {
			var buf bytes.Buffer
			zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
			zw.Write(b)
			zw.Close()
			f.gz = buf.Bytes()
		}
		files[n] = f
	}
	return files, hex.EncodeToString(all.Sum(nil))[:10], nil
}

// serveStatic: a file requested with the current version is cached for a
// year and marked immutable, since that address can never change. Anything
// else is cached for an hour.
func (s *Server) serveStatic(c *Ctx) {
	name := strings.TrimPrefix(c.r.URL.Path, "/static/")
	f := s.static[name]
	if f == nil {
		http.NotFound(c.w, c.r)
		return
	}
	h := c.w.Header()
	if c.r.URL.Query().Get("v") == s.assetVersion {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=3600")
	}
	h.Set("Content-Type", f.ctype)
	h.Add("Vary", "Accept-Encoding")
	etag := f.etag
	body := f.data
	if f.gz != nil && acceptsGzip(c.r) {
		h.Set("Content-Encoding", "gzip")
		body = f.gz
		etag = "W/" + etag
	}
	h.Set("ETag", etag)
	if match := c.r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, f.etag) {
		c.w.WriteHeader(http.StatusNotModified)
		return
	}
	c.w.WriteHeader(200)
	if c.r.Method != "HEAD" {
		c.w.Write(body)
	}
}
