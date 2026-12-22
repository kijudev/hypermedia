package auth

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"hypermedia/pkg/clock"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/msg"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/sqlite"
	"hypermedia/pkg/validate"
)

type Options struct {
	DB          *sqlite.DB
	Passwords   Hasher
	Publisher   Publisher
	Clock       clock.Clock
	Logger      *slog.Logger
	IdleTimeout time.Duration
	MaxAge      time.Duration
	MaxSessions int
}

func (o Options) withDefaults() Options {
	if o.Publisher == nil {
		o.Publisher = discard{}
	}

	if o.Clock == nil {
		o.Clock = clock.System{}
	}

	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	if o.IdleTimeout <= 0 {
		o.IdleTimeout = DefaultIdleTimeout
	}

	if o.MaxAge <= 0 {
		o.MaxAge = DefaultMaxAge
	}

	if o.MaxSessions <= 0 {
		o.MaxSessions = DefaultMaxSessions
	}

	return o
}

type Hasher interface {
	Hash(password string) string
	Verify(password, hash string) (ok, needsRehash bool, err error)
}

type Publisher interface {
	Publish(ctx context.Context, e msg.Message) error
}

type discard struct{}

func (discard) Publish(context.Context, msg.Message) error { return nil }

type Service struct {
	opts       Options
	repo       *repository
	log        *slog.Logger
	clock      clock.Clock
	touchAfter time.Duration

	// dummyHash is verified against when an email is unknown, so a failed
	// login takes as long either way.
	dummyHash string
}

// New builds a Service; it panics without DB or Passwords.
func New(opts Options) *Service {
	if opts.DB == nil || opts.Passwords == nil {
		panic("auth: Options.DB and Passwords are required")
	}

	opts = opts.withDefaults()

	return &Service{
		opts:       opts,
		repo:       &repository{conn: opts.DB.Conn()},
		log:        opts.Logger,
		clock:      opts.Clock,
		touchAfter: min(touchInterval, opts.IdleTimeout/touchIdleParts),
		dummyHash:  opts.Passwords.Hash(secure.GenerateToken()),
	}
}

// publish announces e. The change is already committed, so a failure (the
// bus shutting down) is logged, not returned.
func (s *Service) publish(ctx context.Context, e msg.Message) {
	if err := s.opts.Publisher.Publish(ctx, e); err != nil {
		s.log.WarnContext(ctx, "publish event", "kind", e.Kind(), logging.Err(err))
	}
}

func checkPassword(v *validate.Validator, field, password, email string) {
	v.String(field, password).Required()

	code, params := secure.CheckPassword(password, email)
	v.Check(code == "", field, code, params...)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
