# run

`pkg/run` starts the app's long-running parts together and stops them together, with a deadline.

```go
err := run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logger},
	run.Component{Name: "http", Run: run.HTTPServer(srv, cfg.ShutdownTimeout*8/10)},
	run.Component{Name: "jobs", Run: workers.Run},
)
```

## Components

A `Component` is a name and a `Run(ctx) error` that blocks until `ctx` is cancelled, then cleans up and returns.

```go
func (w *Workers) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.poll(ctx)
		}
	}
}
```

## Shutdown

Shutdown starts on the first of:

- SIGINT or SIGTERM. After that, signals go back to their default, so a second Ctrl-C kills the process at once.
- Any component returning, with or without an error (e.g. the port is taken). A panic counts as an error.

Then every component's context is cancelled and they get `ShutdownTimeout` to return. `Run` returns the failed components' errors joined, an error if the deadline passed, or nil for a clean stop.

## HTTP

`run.HTTPServer(srv, timeout)` wraps an `*http.Server`: on shutdown it stops accepting connections and waits up to `timeout` for requests in flight, then closes what's left (long-lived SSE streams). Give it less than `ShutdownTimeout`, so `Run` doesn't give up first.
