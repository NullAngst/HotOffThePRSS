package state

import (
	"database/sql"

	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// The time step of the last accepted two-factor code per account, so a code
// can be used once only, even within its 30 seconds.

// LastUsedStep is the step of the account's last accepted code.
func LastUsedStep(q storage.Querier, userID string) (int64, bool) {
	var s int64
	err := q.QueryRow("SELECT step FROM totp_used WHERE user_id = ?", userID).Scan(&s)
	if err == sql.ErrNoRows || err != nil {
		return 0, false
	}
	return s, true
}

// RecordUsedStep stores the step of an accepted code.
func RecordUsedStep(q storage.Querier, userID string, step int64) error {
	_, err := q.Exec("INSERT INTO totp_used(user_id, step) VALUES (?, ?) "+
		"ON CONFLICT(user_id) DO UPDATE SET step = excluded.step", userID, step)
	return err
}

// ForgetUsedStep clears it, when two-factor sign-in is turned on or off.
func ForgetUsedStep(q storage.Querier, userID string) error {
	_, err := q.Exec("DELETE FROM totp_used WHERE user_id = ?", userID)
	return err
}
