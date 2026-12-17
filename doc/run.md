# run

`pkg/run` starts the app's long-running parts in order and stops them in reverse order, within one deadline.

```go
err := run.Run(ctx, run.Options{ShutdownTimeout: cfg.ShutdownTimeout, Logger: logging.Module(logger, "run")},
	run.Component{Name: "events", Run: bus.Run},           // started first, stopped last
	run.Component{Name: "http", Run: run.HTTPServer(srv)}, // started last, stopped first
)
```

**Order rule:** list a component after everything it uses. HTTP handlers publish events, so `http` comes after `events`; during shutdown, requests still finishing can publish because the bus is still running.

## Components

A `Component` is a name and a `Run(ctx) error` that blocks until `ctx` is cancelled, then cleans up by `run.Deadline(ctx)` and returns.

```go
func (w *Workers) Run(ctx context.Context) error {
	<-ctx.Done()

	dl, _ := run.Deadline(ctx) // finish in-flight work by then
	return w.finish(dl)
}
```

## Shutdown

Shutdown starts on the first of:

- SIGINT or SIGTERM. After that, signals go back to their default, so a second Ctrl-C kills the process at once.
- Any component returning, with or without an error (e.g. the port is taken). A panic counts as an error.

Then components are stopped one at a time, last started first: its context is cancelled and `Run` waits for it to return before cancelling the next.

| Deadline            | Meaning                                                                   |
| ------------------- | ------------------------------------------------------------------------- |
| `run.Deadline(ctx)` | 90% of `ShutdownTimeout`: components should be done by then               |
| `ShutdownTimeout`   | `Run` gives up, logs which components are still running, returns an error |

`ShutdownTimeout` defaults to `run.DefaultShutdownTimeout` (10s) and the logger to `slog.Default()`. `Run` returns the failed components' errors joined, a timeout error, or nil for a clean stop. `LOG_LEVEL=info,run=debug` logs each `stopping` step.

## Waiting for work in flight

A component that runs work in the background (event handlers, job workers) stops taking new work when its context is cancelled, then uses `run.Drain` to wait for the rest:

```go
<-ctx.Done()

if run.Drain(ctx, &wg, fallback, cancelWork) {
	log.Warn("work still running at deadline was cancelled")
}
```

`Drain` waits until `run.Deadline(ctx)` (or `fallback` outside `Run`); if time runs out it calls `cancelWork`, waits for the work to return and reports `true`.

## HTTP

`run.HTTPServer(srv)` wraps an `*http.Server`: on shutdown it stops accepting connections, waits for requests in flight until `run.Deadline`, then closes what's left (long-lived SSE streams).
