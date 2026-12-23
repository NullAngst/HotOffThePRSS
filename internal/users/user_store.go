package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sort"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// StoreError means user.json exists but can not be read.
type StoreError struct{ Msg string }

func (e *StoreError) Error() string { return e.Msg }

func (u *User) toMap() map[string]any {
	m := map[string]any{}
	for k, v := range u.Extra {
		m[k] = v
	}
	m["id"], m["username"], m["password"], m["role"], m["session_epoch"] = u.ID, u.Username, u.Password, u.Role, u.SessionEpoch
	if u.TOTPSecret != "" {
		codes := make([]any, len(u.RecoveryCodes))
		for i, c := range u.RecoveryCodes {
			codes[i] = c
		}
		m["totp_secret"], m["recovery_codes"] = u.TOTPSecret, codes
	}
	return m
}

func usersToList(list []*User) []any {
	out := make([]any, len(list))
	for i, u := range list {
		out[i] = u.toMap()
	}
	return out
}

func canonical(v any) string {
	b, _ := json.Marshal(v)
	var x any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	_ = d.Decode(&x)
	b, _ = json.Marshal(x)
	return string(b)
}

// MarshalJSON writes an account with its keys in a readable order.
func (u *User) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	write := func(k string, v any) {
		if b.Len() > 1 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(v)
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	write("id", u.ID)
	write("username", u.Username)
	write("role", u.Role)
	write("session_epoch", u.SessionEpoch)
	write("password", u.Password)
	if u.TOTPSecret != "" {
		write("totp_secret", u.TOTPSecret)
		codes := u.RecoveryCodes
		if codes == nil {
			codes = []string{}
		}
		write("recovery_codes", codes)
	}
	keys := make([]string, 0, len(u.Extra))
	for k := range u.Extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		write(k, u.Extra[k])
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Load reads user.json. A missing or empty file means no accounts yet. With
// strict a damaged file returns *StoreError: the web UI relies on that to
// refuse first-time setup, since treating a damaged file as "no users" would
// let anyone who reaches the page create a new Owner over it. A file that
// parses but holds no usable account counts as damaged too.
func Load(strict bool) ([]*User, error) {
	b, err := os.ReadFile(storage.UserFile)
	if os.IsNotExist(err) {
		return nil, nil
	}
	var raw any = []any{}
	if err == nil && len(bytes.TrimSpace(b)) > 0 {
		raw, err = config.Decode(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	}
	var list []*User
	if err == nil {
		list, _ = Normalize(raw)
		if empty, ok := raw.([]any); len(list) == 0 && !(ok && len(empty) == 0) {
			err = errors.New("it holds no usable account")
		}
	}
	if err != nil {
		if strict {
			return nil, &StoreError{err.Error()}
		}
		log.Printf("Warning: user.json unreadable (%v).", err)
		return nil, nil
	}
	return list, nil
}

// Save writes user.json. Callers hold the "users" lock.
func Save(list []*User) error {
	list, _ = Normalize(usersToList(list))
	if list == nil {
		list = []*User{}
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return storage.AtomicWrite(storage.UserFile, b, 0o600)
}

// Edit reads, changes and writes user.json under the lock.
func Edit(fn func(list *[]*User) error) error {
	unlock, err := storage.FileLock("users")
	if err != nil {
		return err
	}
	defer unlock()
	list, err := Load(true)
	if err != nil {
		return err
	}
	if err := fn(&list); err != nil {
		return err
	}
	return Save(list)
}

// Find returns the account with that id, or nil.
func Find(list []*User, id string) *User {
	for _, u := range list {
		if u.ID == id {
			return u
		}
	}
	return nil
}
