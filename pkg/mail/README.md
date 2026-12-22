# mail

`pkg/mail` sends email through the `Mailer` interface. The app picks the implementation: `Console` in dev, SMTP later.

```go
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

type Message struct {
	To      string
	Subject string
	Text    string // required
	HTML    string // optional alternative
}
```

## Console

```go
m := mail.NewConsole(mail.ConsoleOptions{Logger: logging.Module(logger, "mail")})
```

Logs each message at `INFO` (`to`, `subject`, `text`) instead of sending it, so links in emails can be followed from the log. Dev only: bodies may hold secrets such as reset links.

## Rules

- **Never send inline in a request.** Sending is slow and can fail: enqueue a [job](../jobs/README.md) whose handler calls `Send`, in the same transaction as the write that caused it.
- Implementations must be safe for concurrent use; job workers call `Send` in parallel.
