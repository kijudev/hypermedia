# clock

`pkg/clock` gives code the current time through an interface, so tests can control it. Anything that compares against "now" (session expiry, job scheduling) takes a `clock.Clock` instead of calling `time.Now()`.

```go
type Clock interface {
	Now() time.Time
}
```

| Type               | Use                                                     |
| ------------------ | ------------------------------------------------------- |
| `clock.System{}`   | real time, in the app                                   |
| `clock.NewFake(t)` | tests: time stands still until `Set(t)` or `Advance(d)` |

```go
// app
svc := auth.New(auth.Options{DB: db, Passwords: pw, Clock: clock.System{}})

// test
c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
svc := auth.New(auth.Options{DB: db, Passwords: pw, Clock: c})
c.Advance(8 * 24 * time.Hour) // session is now past its idle timeout
```

`Fake` is safe for concurrent use.
