package users

import (
	"fmt"

	"github.com/NullAngst/HotOffThePRSS/internal/casefold"
	"github.com/NullAngst/HotOffThePRSS/internal/pyvalue"
)

// Rules for usernames and passwords.
const (
	MinPasswordLen = 8
	MaxPasswordLen = 256
	MaxUsernameLen = 64
)

// PasswordProblem is why a password is not allowed, or "".
func PasswordProblem(pw string) string {
	n := pyvalue.Len(pw)
	if n < MinPasswordLen {
		return fmt.Sprintf("Passwords need at least %d characters.", MinPasswordLen)
	}
	if n > MaxPasswordLen {
		return fmt.Sprintf("Passwords can be at most %d characters.", MaxPasswordLen)
	}
	return ""
}

// UsernameProblem is why a username is not allowed, or "".
func UsernameProblem(name string, list []*User, excludeID string) string {
	if name == "" {
		return "Enter a username."
	}
	if pyvalue.Len(name) > MaxUsernameLen {
		return fmt.Sprintf("Usernames can be at most %d characters.", MaxUsernameLen)
	}
	for _, u := range list {
		if casefold.Fold(u.Username) == casefold.Fold(name) && u.ID != excludeID {
			return "That username is taken."
		}
	}
	return ""
}

// NewPasswordProblem holds the checks every form that sets a password
// shares. current is the old password, when the form asks for it.
func NewPasswordProblem(pw, confirm string, current *string) string {
	if err := PasswordProblem(pw); err != "" {
		return err
	}
	if pw != confirm {
		return "The passwords do not match."
	}
	if current != nil && pw == *current {
		return "Choose a password different from the current one."
	}
	return ""
}
