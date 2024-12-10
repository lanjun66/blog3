// models/enum/role.go
package enum

type RoleType int8

const (
	AdminRole RoleType = iota + 1
	UserRole
	VisitorRole
)
