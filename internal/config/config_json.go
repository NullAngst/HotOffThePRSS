package config

import (
	"bytes"
	"encoding/json"
	"sort"
)

// kv is one key of a JSON object written in a fixed order.
type kv struct {
	k string
	v any
}

func writeObject(pairs []kv, extra map[string]any) ([]byte, error) {
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		pairs = append(pairs, kv{k, extra[k]})
	}
	var b bytes.Buffer
	b.WriteByte('{')
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(p.k)
		b.Write(kb)
		b.WriteByte(':')
		vb, err := marshalNoEscape(p.v)
		if err != nil {
			return nil, err
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func marshalNoEscape(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// MarshalJSON writes a feed with its keys in a readable order.
func (f Feed) MarshalJSON() ([]byte, error) {
	pairs := []kv{{"id", f.ID}, {"name", f.Name}, {"url", f.URL}}
	if len(f.ExtraURLs) > 0 {
		pairs = append(pairs, kv{"extra_urls", f.ExtraURLs})
	}
	pairs = append(pairs, kv{"update_interval", f.UpdateInterval}, kv{"active", f.Active}, kv{"webhooks", nonNil(f.Webhooks)})
	if f.Cookies != "" {
		pairs = append(pairs, kv{"cookies", f.Cookies})
	}
	if f.UserAgent != "" {
		pairs = append(pairs, kv{"user_agent", f.UserAgent})
	}
	pairs = append(pairs, kv{"alert_enabled", f.AlertEnabled}, kv{"alert_after", f.AlertAfter})
	if f.Mode == "digest" {
		pairs = append(pairs, kv{"mode", f.Mode}, kv{"digest_every", f.DigestEvery})
		if f.DigestAt != "" {
			pairs = append(pairs, kv{"digest_at", f.DigestAt})
		}
		if f.DigestTZ != "" {
			pairs = append(pairs, kv{"digest_tz", f.DigestTZ})
		}
	}
	if f.Filters != nil {
		pairs = append(pairs, kv{"filters", f.Filters})
	}
	return writeObject(pairs, f.Extra)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// MarshalJSON writes the ALERTS section.
func (a Alerts) MarshalJSON() ([]byte, error) {
	return writeObject([]kv{{"destinations", nonNil(a.Destinations)}, {"default_after", a.DefaultAfter}}, nil)
}

// MarshalJSON writes the whole file.
func (c Config) MarshalJSON() ([]byte, error) {
	return writeObject([]kv{{"FEEDS", nonNil(c.Feeds)}, {"ALERTS", c.Alerts}, {"version", Version}}, c.Extra)
}

// Encode is the file's bytes, indented with four spaces like the Python
// versions wrote it.
func Encode(c *Config) ([]byte, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "    "); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// canonical is a value as sorted JSON, to tell whether normalizing changed
// anything.
func canonical(v any) string {
	b, err := marshalNoEscape(v)
	if err != nil {
		return ""
	}
	var x any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if d.Decode(&x) != nil {
		return string(b)
	}
	b, _ = marshalNoEscape(x)
	return string(b)
}
