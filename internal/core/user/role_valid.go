package user

// Valid reports whether r is one of the known roles. A new role constant must
// be added here as well.
func (r Role) Valid() bool {
	switch r {
	case RoleLearner, RoleAdministrator:
		return true
	default:
		return false
	}
}
