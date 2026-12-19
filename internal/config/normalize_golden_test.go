package config_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/destinations"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// testdata/normalize.json holds config.json and user.json shapes and what
// the last Python release made of them (make_golden.py). Agreeing with it
// means neither version ever rewrites the other's files.

type golden struct {
	Configs []struct {
		In      json.RawMessage `json:"in"`
		Out     json.RawMessage `json:"out"`
		Changed bool            `json:"changed"`
	} `json:"configs"`
	Users []struct {
		In      json.RawMessage `json:"in"`
		Out     json.RawMessage `json:"out"`
		Changed bool            `json:"changed"`
	} `json:"users"`
	Keys []struct {
		In  json.RawMessage `json:"in"`
		Key string          `json:"key"`
	} `json:"keys"`
}

func canon(t *testing.T, b []byte) string {
	t.Helper()
	v, err := config.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(normNumbers(v))
	return string(out)
}

// normNumbers writes 300 and 300.0 the same way, as JSON does.
func normNumbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		f, _ := x.Float64()
		return f
	case map[string]any:
		for k, e := range x {
			x[k] = normNumbers(e)
		}
	case []any:
		for i, e := range x {
			x[i] = normNumbers(e)
		}
	}
	return v
}

func load(t *testing.T) golden {
	b, err := os.ReadFile("testdata/normalize.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestConfigNormalizesLikePython(t *testing.T) {
	for i, c := range load(t).Configs {
		in, _ := config.Decode(c.In)
		cfg, changed := config.Normalize(in)
		got, _ := json.Marshal(cfg.ToMap())
		if canon(t, got) != canon(t, c.Out) {
			t.Errorf("case %d:\n got  %s\n want %s", i, canon(t, got), canon(t, c.Out))
		}
		if changed != c.Changed {
			t.Errorf("case %d: changed %v, want %v", i, changed, c.Changed)
		}
		// Normalizing again changes nothing.
		again, _ := config.Decode(got)
		if _, ch := config.Normalize(again); ch {
			t.Errorf("case %d: not idempotent", i)
		}
		enc, _ := config.Encode(cfg)
		if canon(t, enc) != canon(t, c.Out) {
			t.Errorf("case %d: the written file differs from the normalized config", i)
		}
	}
}

func TestUsersNormalizeLikePython(t *testing.T) {
	for i, c := range load(t).Users {
		in, _ := config.Decode(c.In)
		list, changed := users.Normalize(in)
		if list == nil {
			list = []*users.User{}
		}
		got, _ := json.Marshal(list)
		if canon(t, got) != canon(t, c.Out) {
			t.Errorf("case %d:\n got  %s\n want %s", i, canon(t, got), canon(t, c.Out))
		}
		if changed != c.Changed {
			t.Errorf("case %d: changed %v, want %v", i, changed, c.Changed)
		}
	}
}

func TestDestinationKeysMatchPython(t *testing.T) {
	for _, c := range load(t).Keys {
		raw, _ := config.Decode(c.In)
		d := destinations.Normalize(raw, "")
		if d == nil || destinations.Key(*d) != c.Key {
			t.Errorf("%s: key differs", bytes.TrimSpace(c.In))
		}
	}
}
