# events

`pkg/events` is an in-memory, asynchronous event bus. Modules announce what happened without knowing who listens. Events are [msg](../msg/README.md) messages, matched to handlers by kind.

```go
// in the publishing module
type UserRegistered struct{ UserID, Email string }

func (UserRegistered) Kind() string { return "auth.user_registered" }

err := bus.Publish(ctx, auth.UserRegistered{UserID: u.ID, Email: u.Email})

// wiring (cmd/web/app.go, registerEventHandlers), before bus.Start
events.Handle(bus, "send-welcome", func(ctx context.Context, e auth.UserRegistered) error {
	_, err := q.Enqueue(ctx, mail.Welcome{UserID: e.UserID, To: e.Email})

	return err
})
```

## Setup

```go
bus := events.New(events.Options{
	Buffer: 64, // per-handler queue (default DefaultBuffer)
	Logger: logging.Module(logger, "events"),
})
// ... events.Handle calls ...
err := bus.Start(ctx)   // before anything that publishes; never fails
err = bus.Shutdown(ctx) // after everything that publishes; drains until ctx ends
```

## Behaviour

| Topic       | Behaviour                                                                                                                                                  |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Matching    | by `Kind()`; an event kind can have many handlers                                                                                                          |
| Delivery    | each handler has its own goroutine and queue; events arrive in publish order                                                                               |
| `Publish`   | returns once queued, not handled; no handlers is a no-op                                                                                                   |
| Full queue  | `Publish` waits for room, until its `ctx` is done (`ctx.Err()`) or the bus closes (`ErrClosed`)                                                            |
| Handler ctx | keeps the publisher's values (request ID, log attributes), not its cancellation                                                                            |
| Errors      | logged with `kind` and `handler`; the handler continues                                                                                                    |
| Panics      | turned into errors (`msg.Call`) and logged; the handler continues                                                                                          |
| Shutdown    | new `Publish` calls get `ErrClosed`; queued events are handled until `Shutdown`'s ctx ends, then handler contexts are cancelled, what's left is logged as lost and `ctx.Err()` is returned |

## Rules

- **Events are lost on a crash.** A handler for anything that must happen (email, billing) only enqueues a job; the job is durable.
- **Handlers are fast.** A slow handler fills its queue and makes `Publish` wait, which slows the request that published.
- **Register while wiring.** `events.Handle` after `Start` panics.
- **Name handlers** after what they do (`send-welcome`); the name shows up in logs.
- **Event types live in the publishing module** (`auth.UserRegistered`); kinds are past-tense facts (`auth.user_registered`), see [msg](../msg/README.md).

## Logs

`TRACE` shows every queued and handled event with its duration (`LOG_LEVEL=info,events=trace`). Failures are `ERROR` with `kind`, `handler` and `error` attributes.
