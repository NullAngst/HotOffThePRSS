package users

import (
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Every place that asks for an existing password checks it here, so all of
// them count failures the same way: sign-in, changing the password, and
// turning two-factor sign-in on or off.

// MaxParallelSignIns is how many passwords are checked at the same moment.
// scrypt takes 32 MB of memory per check, so without a limit a burst of
// sign-ins from anyone could use up the server's memory.
const MaxParallelSignIns = 4

var attemptSlots = make(chan struct{}, MaxParallelSignIns)

// tryPassword checks one password against a stored hash and counts a wrong
// one. It returns *Throttled, without checking, after too many recent
// failures. That test happens inside the slot: attempts sent all at once
// would otherwise pass it before the first of them is counted.
func tryPassword(stored, password string, keys []state.ThrottleKey) (bool, error) {
	attemptSlots <- struct{}{}
	defer func() { <-attemptSlots }()
	db, err := storage.DB()
	if err != nil {
		return false, err
	}
	if seconds := state.SecondsToWait(db, keys); seconds > 0 {
		return false, &Throttled{seconds}
	}
	if CheckPassword(stored, password) {
		return true, nil
	}
	_ = state.RecordFailure(db, keys)
	return false, nil
}

// confirmPassword is for someone already signed in, so a stolen session can
// not guess its way to the password. wrong is the message for a wrong one.
func confirmPassword(u *User, password, address, wrong string) error {
	ok, err := tryPassword(u.Password, password, state.ThrottleKeys(address, u.Username))
	if t, throttled := err.(*Throttled); throttled {
		return fail("Too many wrong passwords. Try again in " + itoa(t.Seconds) + " seconds.")
	}
	if err != nil {
		return err
	}
	if !ok {
		return fail(wrong)
	}
	return nil
}
