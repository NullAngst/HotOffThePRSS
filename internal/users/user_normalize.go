package users

import (
	"crypto/sha1"
	"fmt"

	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

var validRoles = map[string]bool{RoleOwner: true, RoleSuperAdmin: true, RoleAdmin: true}

// uuid5OID is Python's uuid.uuid5(uuid.NAMESPACE_OID, name).
func uuid5OID(name string) string {
	ns := []byte{0x6b, 0xa7, 0xb8, 0x12, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
	h := sha1.New()
	h.Write(ns)
	h.Write([]byte(name))
	s := h.Sum(nil)[:16]
	s[6] = (s[6] & 0x0f) | 0x50
	s[8] = (s[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", s[0:4], s[4:6], s[6:8], s[8:10], s[10:16])
}

var knownUserKeys = map[string]bool{"id": true, "username": true, "password": true, "role": true,
	"session_epoch": true, "totp_secret": true, "recovery_codes": true}

// Normalize brings user.json from any earlier version to the current shape.
// Accepts the single-user object of the first versions and fills in missing
// ids and roles. Exact duplicate usernames are dropped; case variants are
// kept so nothing ever deletes an account. changed says whether the result
// differs from data.
func Normalize(data any) ([]*User, bool) {
	list, ok := data.([]any)
	if m, isMap := data.(map[string]any); isMap {
		list, ok = []any{m}, true
	}
	if !ok {
		list = nil
	}
	var out []*User
	seenIDs, seenNames := map[string]bool{}, map[string]bool{}
	for _, raw := range list {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name := pyvalue.Strip(pyvalue.Str(m["username"]))
		pw, _ := m["password"].(string)
		if name == "" || pw == "" || seenNames[name] {
			continue
		}
		u := &User{Username: name, Password: pw, Extra: map[string]any{}}
		for k, v := range m {
			if !knownUserKeys[k] {
				u.Extra[k] = v
			}
		}
		u.ID = pyvalue.Strip(pyvalue.Str(m["id"]))
		if u.ID == "" || seenIDs[u.ID] {
			u.ID = uuid5OID("user:" + name)
		}
		u.Role, _ = m["role"].(string)
		if !validRoles[u.Role] {
			u.Role = RoleAdmin
		}
		if n, ok := pyvalue.Int(m["session_epoch"]); ok {
			u.SessionEpoch = n
		}
		// An account with a secret keeps it exactly as stored, even one that
		// looks damaged: dropping it would turn 2FA off without anyone asking.
		if secret := m["totp_secret"]; pyvalue.Truthy(secret) {
			if s, ok := secret.(string); ok {
				u.TOTPSecret = s
			} else {
				u.TOTPSecret = pyvalue.Str(secret)
			}
			u.RecoveryCodes = []string{}
			if codes, ok := m["recovery_codes"].([]any); ok {
				for _, c := range codes {
					if s, ok := c.(string); ok {
						u.RecoveryCodes = append(u.RecoveryCodes, s)
					}
				}
			}
		}
		seenIDs[u.ID], seenNames[name] = true, true
		out = append(out, u)
	}
	if len(out) > 0 {
		hasOwner := false
		for _, u := range out {
			hasOwner = hasOwner || u.Role == RoleOwner
		}
		if !hasOwner {
			out[0].Role = RoleOwner
		}
	}
	return out, canonical(usersToList(out)) != canonical(data)
}
