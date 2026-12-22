# msg

`pkg/msg` is what [events](../events/README.md) and [jobs](../jobs/README.md) share, so both read the same:

| events                            | jobs                          |
| --------------------------------- | ----------------------------- |
| `events.Handle(bus, "name", fn)`  | `jobs.Handle(q, "name", fn)`  |
| `bus.Publish(ctx, e)`             | `q.Enqueue(ctx, j, opts...)`  |
| many handlers per kind, in memory | one handler per kind, durable |

## Messages

An event or a job is a plain struct with a stable kind name:

```go
// event: what happened
type UserRegistered struct{ UserID, Email string }

func (UserRegistered) Kind() string { return "auth.user_registered" }

// job: what to do
type Welcome struct{ UserID, To string }

func (Welcome) Kind() string { return "mail.welcome" }
```

- Kinds are `module.snake_case`: a past-tense fact for events, a task for jobs.
- The kind identifies the message in logs and, for jobs, in the database, so it never changes when the Go type is renamed.
- One kind, one Go type: a handler gets an error if a message of another type arrives under its kind.
- Fields are plain values (IDs, strings, numbers), not live objects; jobs are stored as JSON.

## Handlers

```go
type Handler[T Message] func(ctx context.Context, m T) error
```

Both packages call handlers through `msg.Call`, which turns a panic into an error. Handler names describe what the handler does (`send-welcome`) and appear in logs as `handler=`, next to `kind=`.

## Permanent errors

`msg.Permanent(err)` marks an error that retrying won't fix. A job fails at once instead of being retried; for events it makes no difference (they are never retried). `msg.IsPermanent(err)` checks for it.

```go
if !secure.ValidID("usr", j.UserID) {
	return msg.Permanent(fmt.Errorf("bad user id %q", j.UserID))
}
```
