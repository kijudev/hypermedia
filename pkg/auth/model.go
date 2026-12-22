package auth

import (
	"slices"
	"time"
)

type Role string

const (
	RoleUser   Role = "user"
	RoleEditor Role = "editor"
	RoleAdmin  Role = "admin"
)

type Permission string

const (
	PermEditContent Permission = "content.edit"
	PermManageUsers Permission = "users.manage"
)

// permissions is the one table of rules: what each role may do. Roles
// don't nest; a role can do exactly what is listed here. The migration's
// CHECK lists the same roles.
var permissions = map[Role][]Permission{
	RoleUser:   nil,
	RoleEditor: {PermEditContent},
	RoleAdmin:  {PermEditContent, PermManageUsers},
}

// Roles is every role, lowest first, e.g. for a select.
func Roles() []Role {
	return []Role{RoleUser, RoleEditor, RoleAdmin}
}

func (r Role) Valid() bool {
	_, ok := permissions[r]

	return ok
}

func (r Role) Can(p Permission) bool {
	return slices.Contains(permissions[r], p)
}

type User struct {
	ID        string
	Email     string
	Name      string
	Role      Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u User) Can(p Permission) bool {
	return u.Role.Can(p)
}

func (u User) Public() UserPublic {
	return UserPublic{ID: u.ID, Name: u.Name, Role: u.Role}
}

// UserPublic is what anyone may see of a user: no email, no timestamps.
type UserPublic struct {
	ID   string
	Name string
	Role Role
}

// UserCreate is the input of Register (which ignores Role: sign-ups are
// always RoleUser) and CreateUser.
type UserCreate struct {
	Email    string
	Name     string
	Password string
	Role     Role
}

// UserUpdate replaces a user's profile: every field is set.
type UserUpdate struct {
	Email string
	Name  string
}

type Session struct {
	ID         string // ses_...; safe to show and to use in URLs
	UserID     string
	CreatedAt  time.Time
	LastSeenAt time.Time // updated at most about once an hour
	ExpiresAt  time.Time // absolute; idle expiry is LastSeenAt + IdleTimeout
	Meta       Meta
}

type SignedIn struct {
	User    User
	Session Session
	Token   string
}

type Meta struct {
	UserAgent string
	IP        string
}
