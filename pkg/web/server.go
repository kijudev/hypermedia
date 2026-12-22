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
	Addr    string // host:port; ":0" picks a free port
	Handler http.Handler
	Logger  *slog.Logger

	// Fail is called when serving fails after Start, to trigger shutdown
	// (the cancel func of context.WithCancelCause). Without it the error is
	// only logged.
	Fail              context.CancelCauseFunc
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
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

func (s *Server) Addr() net.Addr {
	return s.addr
}

func (s *Server) Shutdown(ctx context.Context) error {
	err := s.srv.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(err, s.srv.Close())
	}

	return err
}
