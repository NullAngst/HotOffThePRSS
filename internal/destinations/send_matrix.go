package destinations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Matrix rooms, posted as notices by a bot account.

// Bytes. An event is limited to 65536, and carries every line twice: as HTML
// and as plain text.
const matrixDigestMax = 30000

var matrixRooms sync.Map // "homeserver|alias" -> room id

// quoteAll is Python's urllib.parse.quote(s, safe=""): everything but
// letters, digits and _.-~ is percent-encoded.
func quoteAll(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// matrixRoomID uses room ids as they are and remembers resolved aliases
// until a post fails.
func matrixRoomID(d Destination) (string, string) {
	room := d.Target
	if strings.HasPrefix(room, "!") {
		return room, ""
	}
	base := strings.TrimRight(d.URL, "/")
	cacheKey := base + "|" + room
	if v, ok := matrixRooms.Load(cacheKey); ok {
		return v.(string), ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), ConnectTimeout+HTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/_matrix/client/v3/directory/room/"+quoteAll(room), nil)
	if err != nil {
		return "", "Could not reach the homeserver"
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Authorization", "Bearer "+d.Token)
	resp, err := httpClient().Do(req)
	if err != nil {
		return "", "Could not reach the homeserver"
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", strings.TrimSpace(fmt.Sprintf("Could not resolve room alias %s (%d) %s", room, resp.StatusCode, errorDetail(body)))
	}
	var j struct {
		RoomID string `json:"room_id"`
	}
	if json.Unmarshal(body, &j) != nil || j.RoomID == "" {
		return "", "Could not resolve room alias " + room
	}
	matrixRooms.Store(cacheKey, j.RoomID)
	return j.RoomID, ""
}

func randomTxn() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// matrixPut sends one event. The transaction id is fixed per (destination,
// article), so the homeserver drops a repeat of a send whose answer was lost.
func matrixPut(d Destination, txn string, content map[string]any, quick bool) Result {
	rid, errMsg := matrixRoomID(d)
	if errMsg != "" {
		return Result{Message: errMsg}
	}
	if txn == "" {
		txn = randomTxn()
	}
	u := strings.TrimRight(d.URL, "/") + "/_matrix/client/v3/rooms/" + quoteAll(rid) + "/send/m.room.message/prss" + txn
	res := send(request{Method: "PUT", URL: u, JSON: content, Quick: quick,
		Headers: map[string]string{"Authorization": "Bearer " + d.Token}})
	if !res.OK {
		// The alias may point to another room by now. Look it up again next time.
		matrixRooms.Delete(strings.TrimRight(d.URL, "/") + "|" + d.Target)
	}
	return res
}

func sendMatrix(d Destination, a Article, quick bool) Result {
	return matrixPut(d, a.UID, map[string]any{"msgtype": "m.notice", "body": plainMessage(a), "m.mentions": map[string]any{},
		"format": "org.matrix.custom.html", "formatted_body": strings.Join(htmlMessageParts(a), "<br>")}, quick)
}

// sendMatrixText: "m.mentions": {} opts out of clients highlighting names
// found in the text.
func sendMatrixText(d Destination, text string, a Article, quick bool) Result {
	return matrixPut(d, a.UID, map[string]any{"msgtype": "m.notice", "body": text, "m.mentions": map[string]any{}}, quick)
}

func matrixDigestLine(it DigestItem) string {
	title := HTMLEscape(it.Title)
	if it.Link != "" {
		return `<li><a href="` + HTMLEscape(it.Link) + `">` + title + `</a></li>`
	}
	return "<li>" + title + "</li>"
}

func sendMatrixDigest(d Destination, dg Digest, quick bool) Result {
	lines := []string{dg.Header}
	for _, it := range dg.Items {
		l := "- " + it.Title
		if it.Link != "" {
			l += " " + it.Link
		}
		lines = append(lines, l)
	}
	content := map[string]any{"msgtype": "m.notice", "body": strings.Join(lines, "\n"), "m.mentions": map[string]any{},
		"format": "org.matrix.custom.html", "formatted_body": "<b>" + HTMLEscape(dg.Header) + "</b><ul>" + strings.Join(dg.Lines, "") + "</ul>"}
	return matrixPut(d, dg.UID, content, quick)
}
