// Package users manages accounts in user.json: sign-in, passwords, roles,
// two-factor sign-in and restore. The file format and password hashes are
// the ones the Python release wrote, so every account keeps working.
package users

// Roles, highest first.
const (
	RoleOwner      = "owner"
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
)

// User is one account. Keys this program does not know are kept in Extra.
type User struct {
	ID            string
	Username      string
	Password      string // a Werkzeug password hash
	Role          string
	SessionEpoch  int
	TOTPSecret    string
	RecoveryCodes []string // SHA-256 hashes, present while TOTPSecret is set
	Extra         map[string]any
}

// ActionError carries a message meant for the person who tried the action.
type ActionError struct{ Msg string }

func (e *ActionError) Error() string { return e.Msg }

func fail(msg string) error { return &ActionError{msg} }
