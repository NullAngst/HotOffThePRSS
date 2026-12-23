package users

import (
	"database/sql"
	"strconv"
	"sync"

	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

const freeAttemptsAccount = 10

func itoa(n int) string { return strconv.Itoa(n) }

func twoFactorKeys(userID, address string) []state.ThrottleKey {
	if address == "" {
		address = "?"
	}
	return []state.ThrottleKey{{Key: "2fa:" + userID, Free: freeAttemptsAccount}, {Key: "ip:" + address, Free: state.FreeAttemptsAddress}}
}

// oneCodeAtATime: guesses sent all at once would otherwise pass the throttle
// check before the first of them is counted, and six digits are few enough
// for that to matter.
var oneCodeAtATime sync.Mutex

// useRecoveryCode removes the code it matched; returns how many are left,
// or -1. A code that could not be removed is an error: it would work again.
func useRecoveryCode(userID, code string) (int, error) {
	left := -1
	err := Edit(func(list *[]*User) error {
		u := Find(*list, userID)
		if u == nil || u.TOTPSecret == "" {
			return nil
		}
		if found := matchCode(u.RecoveryCodes, code); found != "" {
			kept := u.RecoveryCodes[:0]
			for _, h := range u.RecoveryCodes {
				if h != found {
					kept = append(kept, h)
				}
			}
			u.RecoveryCodes = kept
			left = len(kept)
		}
		return nil
	})
	return left, err
}

// CheckSecondFactor checks a code from the authenticator app or a recovery
// code. Returns ("code", 0) or ("recovery", codes left). Failures are
// throttled per account, so spreading guesses over many addresses does not
// help, and per address.
func CheckSecondFactor(userID, code, address string) (string, int, error) {
	db, err := storage.DB()
	if err != nil {
		return "", 0, err
	}
	oneCodeAtATime.Lock()
	defer oneCodeAtATime.Unlock()
	keys := twoFactorKeys(userID, address)
	if wait := state.SecondsToWait(db, keys); wait > 0 {
		return "", 0, fail("Too many wrong codes. Try again in " + itoa(wait) + " seconds.")
	}
	list, err := Load(true)
	if err != nil {
		return "", 0, err
	}
	u := Find(list, userID)
	if u == nil || u.TOTPSecret == "" {
		return "", 0, fail("Two-factor sign-in is not set up for this account.")
	}
	ok := false
	if err := storage.WithTx(func(tx *sql.Tx) error {
		var e error
		ok, e = AcceptCode(tx, userID, u.TOTPSecret, code)
		return e
	}); err != nil {
		return "", 0, err
	}
	if ok {
		_ = state.ClearUserKey(db, keys)
		return "code", 0, nil
	}
	if looksLikeRecoveryCode(code) {
		left, err := useRecoveryCode(userID, code)
		if err != nil {
			return "", 0, err
		}
		if left >= 0 {
			_ = state.ClearUserKey(db, keys)
			return "recovery", left, nil
		}
	}
	_ = state.RecordFailure(db, keys)
	return "", 0, fail("That code is wrong or was already used.")
}
