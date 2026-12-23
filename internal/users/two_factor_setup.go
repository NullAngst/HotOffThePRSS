package users

import (
	"database/sql"

	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Turning two-factor sign-in on and off, and new recovery codes. Every
// change bumps the account's session epoch, which signs out its other
// sessions.

func checkOwnPassword(userID, password, address string) error {
	list, err := Load(true)
	if err != nil {
		return err
	}
	me := Find(list, userID)
	if me == nil {
		return fail("That user no longer exists.")
	}
	return confirmPassword(me, password, address, "Your password is wrong.")
}

// EnableTwoFactor returns the recovery codes to show once and the new
// session epoch. The code must come from the new secret, which proves the
// app was set up.
func EnableTwoFactor(userID, secret, password, code, address string) ([]string, int, error) {
	var codes []string
	epoch := 0
	err := Edit(func(list *[]*User) error {
		me := Find(*list, userID)
		if me == nil {
			return fail("That user no longer exists.")
		}
		if me.TOTPSecret != "" {
			return fail("Two-factor sign-in is already on.")
		}
		if err := confirmPassword(me, password, address, "Your password is wrong."); err != nil {
			return err
		}
		ok := false
		if err := storage.WithTx(func(tx *sql.Tx) error {
			if err := state.ForgetUsedStep(tx, userID); err != nil {
				return err
			}
			var e error
			ok, e = AcceptCode(tx, userID, secret, code)
			return e
		}); err != nil {
			return err
		}
		if !ok {
			return fail("That code does not match. Check the time on your phone and try again.")
		}
		var hashes []string
		codes, hashes = NewCodes()
		me.TOTPSecret, me.RecoveryCodes = secret, hashes
		me.SessionEpoch++
		epoch = me.SessionEpoch
		return nil
	})
	return codes, epoch, err
}

func forgetUsed(userID string) {
	if db, err := storage.DB(); err == nil {
		_ = state.ForgetUsedStep(db, userID)
	}
}

// DisableTwoFactor returns the new session epoch.
func DisableTwoFactor(userID, password, code, address string) (int, error) {
	if err := checkOwnPassword(userID, password, address); err != nil {
		return 0, err
	}
	if _, _, err := CheckSecondFactor(userID, code, address); err != nil {
		return 0, err
	}
	epoch := 0
	err := Edit(func(list *[]*User) error {
		me := Find(*list, userID)
		if me == nil {
			return fail("That user no longer exists.")
		}
		me.TOTPSecret, me.RecoveryCodes = "", nil
		me.SessionEpoch++
		epoch = me.SessionEpoch
		return nil
	})
	if err == nil {
		forgetUsed(userID)
	}
	return epoch, err
}

// RegenerateRecoveryCodes replaces all recovery codes.
func RegenerateRecoveryCodes(userID, password, code, address string) ([]string, error) {
	if err := checkOwnPassword(userID, password, address); err != nil {
		return nil, err
	}
	if _, _, err := CheckSecondFactor(userID, code, address); err != nil {
		return nil, err
	}
	codes, hashes := NewCodes()
	err := Edit(func(list *[]*User) error {
		me := Find(*list, userID)
		if me == nil {
			return fail("That user no longer exists.")
		}
		if me.TOTPSecret == "" {
			return fail("Two-factor sign-in is not on.")
		}
		me.RecoveryCodes = hashes
		return nil
	})
	return codes, err
}

// RemoveTwoFactor is for a manager helping someone who lost their phone,
// and the server command. Signs the account out everywhere. Returns whether
// it was on.
func RemoveTwoFactor(userID string) (bool, error) {
	had := false
	err := Edit(func(list *[]*User) error {
		me := Find(*list, userID)
		if me == nil {
			return fail("That user no longer exists.")
		}
		had = me.TOTPSecret != ""
		me.TOTPSecret, me.RecoveryCodes = "", nil
		me.SessionEpoch++
		return nil
	})
	if err == nil {
		forgetUsed(userID)
	}
	return had, err
}
