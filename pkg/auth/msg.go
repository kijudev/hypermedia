package auth

// Events, published after the change is committed.

type UserRegistered struct{ UserID, Email string }

func (UserRegistered) Kind() string { return "auth.user_registered" }

// PasswordChanged: every session of the user ended except the new one.
type PasswordChanged struct{ UserID string }

func (PasswordChanged) Kind() string { return "auth.password_changed" }

// SweepSessions is the job that deletes expired sessions. The app registers
// it, so auth doesn't depend on jobs:
//
//	jobs.Handle(q, "sweep-sessions", func(ctx context.Context, _ auth.SweepSessions) error {
//		_, err := svc.SweepSessions(ctx)
//		return err
//	})
//	jobs.Every(q, time.Hour, auth.SweepSessions{})
type SweepSessions struct{}

func (SweepSessions) Kind() string { return "auth.sweep_sessions" }
