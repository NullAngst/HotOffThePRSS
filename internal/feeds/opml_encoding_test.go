package feeds_test

import (
	"testing"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"

	"github.com/NullAngst/HotOffThePRSS/internal/feeds"
)

// Desktop feed readers write OPML in whatever encoding their system uses.
func TestOPMLInOtherEncodings(t *testing.T) {
	doc := func(enc string) string {
		return `<?xml version="1.0" encoding="` + enc + `"?><opml version="1.0"><body><outline text="Café" xmlUrl="https://a.test/feed"/></body></opml>`
	}
	latin1, _ := charmap.ISO8859_1.NewEncoder().String(doc("ISO-8859-1"))
	cp1252, _ := charmap.Windows1252.NewEncoder().String(doc("windows-1252"))
	utf16, _ := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().String(doc("UTF-16"))
	for name, data := range map[string]string{"utf-8": doc("UTF-8"), "utf-8 with a mark": "\ufeff" + doc("utf-8"),
		"latin-1": latin1, "windows-1252": cp1252, "utf-16": utf16} {
		found, err := feeds.ParseOPML([]byte(data))
		if err != nil || len(found) != 1 || found[0].Name != "Café" {
			t.Errorf("%s: %v %v", name, found, err)
		}
	}
}
