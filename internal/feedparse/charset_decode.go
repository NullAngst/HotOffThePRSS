package feedparse

import (
	"bytes"
	"mime"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/encoding/unicode/utf32"
)

// Turning the downloaded bytes into text, trying encodings in feedparser's
// order: the HTTP charset, the XML declaration, a byte order mark, then
// UTF-8 and Windows-1252. The first one that decodes cleanly wins.

var xmlDeclEncoding = regexp.MustCompile(`^<\?xml[^>]*?encoding\s*=\s*["']([A-Za-z0-9._:-]+)["']`)

func sniffBOM(b []byte) (string, int) {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return "utf-8", 3
	case bytes.HasPrefix(b, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return "utf-32be", 4
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE, 0x00, 0x00}):
		return "utf-32le", 4
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return "utf-16be", 2
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return "utf-16le", 2
	case bytes.HasPrefix(b, []byte{0x00, 0x3C, 0x00, 0x3F}):
		return "utf-16be", 0
	case bytes.HasPrefix(b, []byte{0x3C, 0x00, 0x3F, 0x00}):
		return "utf-16le", 0
	}
	return "", 0
}

func lookup(label string) encoding.Encoding {
	switch strings.ToLower(label) {
	case "utf-16be":
		return unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
	case "utf-16le":
		return unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
	case "utf-16":
		return unicode.UTF16(unicode.BigEndian, unicode.ExpectBOM)
	case "utf-32be", "utf-32":
		return utf32.UTF32(utf32.BigEndian, utf32.UseBOM)
	case "utf-32le":
		return utf32.UTF32(utf32.LittleEndian, utf32.IgnoreBOM)
	}
	e, err := htmlindex.Get(label)
	if err != nil {
		return nil
	}
	return e
}

// tryDecode returns the text, or ok=false when this encoding does not fit.
func tryDecode(b []byte, label string) (string, bool) {
	switch strings.ToLower(label) {
	case "utf-8", "utf8":
		if !utf8.Valid(b) {
			return "", false
		}
		return string(b), true
	case "us-ascii", "ascii":
		for _, c := range b {
			if c >= 0x80 {
				return "", false
			}
		}
		return string(b), true
	}
	e := lookup(label)
	if e == nil {
		return "", false
	}
	out, err := e.NewDecoder().Bytes(b)
	if err != nil {
		return "", false
	}
	return string(out), true
}

// decodeBody returns the document as text and the encoding it was read
// with.
func decodeBody(body []byte, contentType string) (string, string) {
	var candidates []string
	if contentType != "" {
		if _, params, err := mime.ParseMediaType(contentType); err == nil && params["charset"] != "" {
			candidates = append(candidates, params["charset"])
		}
	}
	bom, skip := sniffBOM(body)
	head := body[skip:]
	if bom != "" && strings.HasPrefix(bom, "utf-16") || strings.HasPrefix(bom, "utf-32") {
		if s, ok := tryDecode(body[skip:], bom); ok {
			return strings.TrimPrefix(s, "\ufeff"), bom
		}
	}
	if m := xmlDeclEncoding.FindSubmatch(head[:min(len(head), 512)]); m != nil {
		candidates = append(candidates, string(m[1]))
	}
	if bom != "" {
		candidates = append(candidates, bom)
	}
	candidates = append(candidates, "utf-8", "windows-1252")
	for _, c := range candidates {
		if s, ok := tryDecode(head, c); ok {
			return strings.TrimPrefix(s, "\ufeff"), strings.ToLower(c)
		}
	}
	return string(head), "utf-8"
}

// Text decodes any XML document by its byte order mark or declaration.
func Text(body []byte) string {
	s, _ := decodeBody(body, "")
	return s
}

// validXML drops characters XML does not allow, which would otherwise stop
// the parser on the first stray control character.
func validXML(s string) string {
	ok := true
	for _, r := range s {
		if !isXMLChar(r) {
			ok = false
			break
		}
	}
	if ok {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if isXMLChar(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isXMLChar(r rune) bool {
	return r == 0x09 || r == 0x0A || r == 0x0D || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD ||
		r >= 0x10000 && r <= 0x10FFFF
}

// cp1252 is feedparser's fix for text that carries Windows-1252 characters
// as C1 control codes.
var cp1252 = map[rune]rune{128: '\u20ac', 130: '\u201a', 131: '\u0192', 132: '\u201e', 133: '\u2026',
	134: '\u2020', 135: '\u2021', 136: '\u02c6', 137: '\u2030', 138: '\u0160', 139: '\u2039', 140: '\u0152',
	142: '\u017d', 145: '\u2018', 146: '\u2019', 147: '\u201c', 148: '\u201d', 149: '\u2022', 150: '\u2013',
	151: '\u2014', 152: '\u02dc', 153: '\u2122', 154: '\u0161', 155: '\u203a', 156: '\u0153', 158: '\u017e',
	159: '\u0178'}

// fixText applies feedparser's two repairs to every value it stored: text
// that is UTF-8 read as Latin-1 is read again as UTF-8 (only when the
// document was UTF-8), and C1 codes become their Windows-1252 characters.
func fixText(s, docEncoding string) string {
	if docEncoding == "utf-8" || docEncoding == "utf8" {
		latin := true
		high := false
		for _, r := range s {
			if r > 0xFF {
				latin = false
				break
			}
			if r >= 0x80 {
				high = true
			}
		}
		if latin && high {
			b := make([]byte, 0, len(s))
			for _, r := range s {
				b = append(b, byte(r))
			}
			if utf8.Valid(b) {
				s = string(b)
			}
		}
	}
	return strings.Map(func(r rune) rune {
		if m, ok := cp1252[r]; ok {
			return m
		}
		return r
	}, s)
}
