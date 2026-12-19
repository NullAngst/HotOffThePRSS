package users

import (
	"crypto/rand"
	"encoding/hex"
	"log"

	"github.com/NullAngst/HotOffThePRSS/internal/casefold"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// dummyHash is checked when the username does not exist, so the response
// time does not reveal whether it does.
var dummyHash = func() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return HashPassword(hex.EncodeToString(b))
}()

// Throttled means too many attempts failed recently.
type Throttled struct{ Seconds int }

func (t *Throttled) Error() string { return "throttled" }

func findByName(list []*User, name string) *User {
	for _, u := range list {
		if u.Username == name {
			return u
		}
	}
	var match *User
	n := 0
	for _, u := range list {
		if casefold.Fold(u.Username) == casefold.Fold(name) {
			match = u
			n++
		}
	}
	if n == 1 {
		return match
	}
	return nil
}

// upgradeHash re-hashes a password stored with an older method (pbkdf2 from
// early versions). Never blocks a sign-in.
func upgradeHash(u *User, password string) {
	if isCurrentMethod(u.Password) {
		return
	}
	old := u.Password
	err := Edit(func(list *[]*User) error {
		for _, x := range *list {
			if x.ID == u.ID && x.Password == old {
				x.Password = HashPassword(password)
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("[web] Could not upgrade the password hash for %s: %v", u.Username, err)
	}
}

// SignIn returns the user, or nil on a wrong name or password, or a
// *Throttled error.
func SignIn(list []*User, username, password, address string) (*User, error) {
	db, err := storage.DB()
	if err != nil {
		return nil, err
	}
	keys := state.ThrottleKeys(address, username)
	if wait := state.SecondsToWait(db, keys); wait > 0 {
		return nil, &Throttled{wait}
	}
	u := findByName(list, username)
	stored := dummyHash
	if u != nil {
		stored = u.Password
	}
	if !CheckPassword(stored, password) || u == nil {
		_ = state.RecordFailure(db, keys)
		return nil, nil
	}
	_ = state.ClearUserKey(db, keys)
	upgradeHash(u, password)
	return u, nil
}
