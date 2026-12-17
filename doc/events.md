# events

`pkg/events` is an in-memory, asynchronous event bus, typed by Go type. Modules announce what happened without knowing who listens.

```go
// in the publishing module
type UserRegistered struct{ UserID, Email string }

err := events.Publish(ctx, bus, auth.UserRegistered{UserID: u.ID, Email: u.Email})

// wiring (cmd/web), before run.Run
events.Subscribe(bus, "send-welcome", func(ctx context.Context, e auth.UserRegistered) error {
	return q.Enqueue(ctx, mail.Welcome{To: e.Email})
})
```

## Setup

```go
bus := events.New(events.Options{
	Buffer: 64, // per-subscriber queue (default 64)
	Logger: logging.Module(logger, "events"),
})
// ... Subscribe calls ...
run.Component{Name: "events", Run: bus.Run} // before anything that publishes
```

Under `run.Run` the bus drains until `run.Deadline`; `DrainTimeout` (default 5s) applies only outside it.

## Behaviour

| Topic       | Behaviour                                                                                                                                                  |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Matching    | by the static Go type `T` of `Publish[T]` and `Subscribe[T]`; publish values, not pointers                                                                 |
| Delivery    | each subscriber has its own goroutine and queue; events arrive in publish order                                                                            |
| `Publish`   | returns once queued, not handled; no subscribers is a no-op                                                                                                |
| Full queue  | `Publish` waits for room, until its `ctx` is done (`ctx.Err()`) or the bus closes (`ErrClosed`)                                                            |
| Handler ctx | keeps the publisher's values (request ID, log attributes), not its cancellation                                                                            |
| Errors      | logged with event and subscriber; the subscriber continues                                                                                                 |
| Panics      | recovered and logged; the subscriber continues                                                                                                             |
| Shutdown    | new `Publish` calls get `ErrClosed`; queued events are handled until `run.Deadline`, then handler contexts are cancelled and what's left is logged as lost |

## Rules

- **Events are lost on a crash.** A handler for anything that must happen (email, billing) only enqueues a job; the job is durable.
- **Handlers are fast.** A slow handler fills its queue and makes `Publish` wait, which slows the request that published.
- **Subscribe while wiring.** `Subscribe` after `Run` panics.
- **Name subscribers** after what they do (`send-welcome`); the name shows up in logs.
- **Event types live in the publishing module** (`auth.UserRegistered`) and are plain structs with IDs and values, not live objects.

## Logs

`TRACE` shows every queued and handled event with its duration (`LOG_LEVEL=info,events=trace`). Failures are `ERROR` with `event`, `subscriber` and `error` attributes.
