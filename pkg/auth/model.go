package auth

import "time"

type User struct {
	ID        string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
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
