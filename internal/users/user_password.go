package users

// ChangeOwnPassword returns the new session epoch, which signs out the
// account's other sessions. A wrong current password counts as a failed
// sign-in, so a stolen session can not guess its way to the password.
func ChangeOwnPassword(u *User, current, next, address string) (int, error) {
	epoch := 0
	err := Edit(func(list *[]*User) error {
		me := Find(*list, u.ID)
		if me == nil {
			return fail("That user no longer exists.")
		}
		if err := confirmPassword(me, current, address, "Your current password is wrong."); err != nil {
			return err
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
