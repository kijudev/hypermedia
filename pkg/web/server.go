package web

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"hypermedia/pkg/logging"
)

type ServerOptions struct {
	Addr    string       // host:port; ":0" picks a free port
	Handler http.Handler // required
	Logger  *slog.Logger // defaults to slog.Default(); also gets net/http's own errors

	// Fail is called when serving fails after Start, to trigger shutdown
	// (the cancel func of context.WithCancelCause). Without it the error is
	// only logged.
	Fail context.CancelCauseFunc

	// Zero values get the defaults noted.
	ReadHeaderTimeout time.Duration // DefaultReadHeaderTimeout
	IdleTimeout       time.Duration // DefaultIdleTimeout
}

func (o ServerOptions) withDefaults() ServerOptions {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}

	if o.ReadHeaderTimeout <= 0 {
		o.ReadHeaderTimeout = DefaultReadHeaderTimeout
	}

	if o.IdleTimeout <= 0 {
		o.IdleTimeout = DefaultIdleTimeout
	}

	return o
}

// Server runs an HTTP server as a service (Start and Shutdown, see
// pkg/run). Start listens before it returns, so a taken port fails Start.
type Server struct {
	srv  *http.Server
	log  *slog.Logger
	fail context.CancelCauseFunc
	addr net.Addr
}

// NewServer builds a Server; it panics without Options.Handler.
func NewServer(opts ServerOptions) *Server {
	if opts.Handler == nil {
		panic("web: ServerOptions.Handler is required")
	}

	opts = opts.withDefaults()

	return &Server{
		srv: &http.Server{
			Addr:              opts.Addr,
			Handler:           opts.Handler,
			ReadHeaderTimeout: opts.ReadHeaderTimeout,
			IdleTimeout:       opts.IdleTimeout,
			ErrorLog:          slog.NewLogLogger(opts.Logger.Handler(), slog.LevelError),
		},
		log:  opts.Logger,
		fail: opts.Fail,
	}
}

func (s *Server) Start(ctx context.Context) error {
	var lc net.ListenConfig

	ln, err := lc.Listen(ctx, "tcp", s.srv.Addr)
	if err != nil {
		return err
	}

	s.addr = ln.Addr()
	s.log.InfoContext(ctx, "listening", "addr", s.addr.String())

	go func() {
		err := s.srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			return
		}

		if s.fail == nil {
			s.log.ErrorContext(ctx, "serve", logging.Err(err))

			return
		}

		s.fail(err)
	}()

	return nil
}

// Addr is the address the server listens on, after Start.
func (s *Server) Addr() net.Addr {
	return s.addr
}

// Shutdown stops accepting connections and waits for requests in flight;
// connections still open when ctx ends are closed.
func (s *Server) Shutdown(ctx context.Context) error {
	err := s.srv.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(err, s.srv.Close())
	}

	return err
}
