package users

import (
	"crypto/rand"
	"fmt"
)

// NewUUID is a random UUID (version 4).
func NewUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func newUser(username, password, role string) *User {
	return &User{ID: NewUUID(), Username: username, Password: HashPassword(password), Role: role}
}

// CreateOwner makes the Owner at first-time setup. Returns false if
// someone else finished setup first.
func CreateOwner(username, password string) (bool, error) {
	created := false
	err := Edit(func(list *[]*User) error {
		if len(*list) > 0 {
			return nil
		}
		*list = append(*list, newUser(username, password, RoleOwner))
		created = true
		return nil
	})
	return created, err
}

// CreateUser adds a person.
func CreateUser(username, password, role string) error {
	return Edit(func(list *[]*User) error {
		if p := UsernameProblem(username, *list, ""); p != "" {
			return fail(p)
		}
		*list = append(*list, newUser(username, password, role))
		return nil
	})
}

// DeleteUser removes an account. Its sessions stop working on their next
// request, since the account can no longer be found.
func DeleteUser(id string) error {
	return Edit(func(list *[]*User) error {
		out := (*list)[:0]
		for _, u := range *list {
			if u.ID != id || u.Role == RoleOwner {
				out = append(out, u)
			}
		}
		*list = out
		return nil
	})
}

// AssignableRoles: there is exactly one Owner.
var AssignableRoles = map[string]bool{RoleAdmin: true, RoleSuperAdmin: true}

// SetRole changes an account's role.
func SetRole(id, role string) error {
	if !AssignableRoles[role] {
		return fail("Unknown role.")
	}
	found := false
	err := Edit(func(list *[]*User) error {
		for _, u := range *list {
			if u.ID == id && u.Role != RoleOwner {
				u.Role = role
				found = true
			}
		}
		return nil
	})
	if err == nil && !found {
		return fail("That user no longer exists.")
	}
	return err
}
