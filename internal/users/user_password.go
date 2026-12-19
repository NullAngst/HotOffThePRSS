package users

import (
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// ChangeOwnPassword returns the new session epoch, which signs out the
// account's other sessions. A wrong current password counts as a failed
// sign-in, so a stolen session can not guess its way to the password.
func ChangeOwnPassword(u *User, current, next, address string) (int, error) {
	db, err := storage.DB()
	if err != nil {
		return 0, err
	}
	keys := state.ThrottleKeys(address, u.Username)
	if wait := state.SecondsToWait(db, keys); wait > 0 {
		return 0, fail("Too many wrong passwords. Try again in " + itoa(wait) + " seconds.")
	}
	epoch := 0
	err = Edit(func(list *[]*User) error {
		me := Find(*list, u.ID)
		if me == nil || !CheckPassword(me.Password, current) {
			_ = state.RecordFailure(db, keys)
			return fail("Your current password is wrong.")
		}
		me.Password = HashPassword(next)
		me.SessionEpoch++
		epoch = me.SessionEpoch
		return nil
	})
	return epoch, err
}

// SetPassword sets someone else's password and signs them out.
func SetPassword(id, next string) error {
	return Edit(func(list *[]*User) error {
		u := Find(*list, id)
		if u == nil {
			return fail("That user no longer exists.")
		}
		u.Password = HashPassword(next)
		u.SessionEpoch++
		return nil
	})
}
