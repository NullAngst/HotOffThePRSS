package users

var roleRank = map[string]int{RoleOwner: 3, RoleSuperAdmin: 2, RoleAdmin: 1}

// RoleNames are the roles as shown on the pages.
var RoleNames = map[string]string{RoleOwner: "Owner", RoleSuperAdmin: "Super Admin", RoleAdmin: "Admin"}

// Rank orders roles: Owner 3, Super Admin 2, Admin 1.
func Rank(role string) int { return roleRank[role] }

// CanManage: the Owner manages everyone but themselves; Super Admins manage
// Admins. Nobody manages their own account or the Owner here.
func CanManage(actor, target *User) bool {
	if actor == nil || target == nil || target.ID == actor.ID || target.Role == RoleOwner {
		return false
	}
	if actor.Role == RoleOwner {
		return true
	}
	return actor.Role == RoleSuperAdmin && target.Role == RoleAdmin
}
