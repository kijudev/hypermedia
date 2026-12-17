# run

`pkg/run` starts the app's long-running services in order and stops them in reverse, on SIGINT/SIGTERM or when one of them fails.

```go
ctx, fail := context.WithCancelCause(context.Background())
defer fail(nil)

err := run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logger},
	a.Bus,  // started first, stopped last
	a.Jobs,
	web.NewServer(web.ServerOptions{Addr: addr, Handler: h, Logger: httpLog, Fail: fail}),
)
```

## Services

A service implements:

```go
type Service interface {
	Start(ctx context.Context) error    // returns once running
	Shutdown(ctx context.Context) error // stops; gives up when ctx ends
}
```

`events.Bus`, `jobs.Queue` and `web.Server` are services. List each one after what it uses: requests publish events and enqueue jobs, jobs publish events, so the order is bus, queue, server.

## Run

| Situation                 | What happens                                                                 |
| ------------------------- | ---------------------------------------------------------------------------- |
| a `Start` fails           | the services already started are stopped; `Run` returns the start error      |
| SIGINT or SIGTERM         | all services stop in reverse order; `Run` returns `nil` (or Shutdown errors) |
| a service calls `fail(err)` | the same, logged at `ERROR`; `Run` returns `err`                           |
| a second Ctrl-C           | signals are back to their default by then: the process dies at once          |

All `Shutdown` calls share one `ShutdownTimeout` (`DefaultShutdownTimeout`, 10s; `SHUTDOWN_TIMEOUT`).

A service that can fail while running (the HTTP server's `Serve`) takes the `fail` func from `context.WithCancelCause` in its options; `main` owns it.

## Wait

`run.Wait(ctx, &wg)` waits for a `sync.WaitGroup` until ctx ends, then returns `ctx.Err()` without waiting further. `Shutdown` methods use it to drain within their deadline (`events.Bus`, `jobs.Queue`).
