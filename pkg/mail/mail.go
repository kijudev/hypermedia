// Package mail sends email through a Mailer. The app picks the
// implementation: Console in dev, SMTP later.
//
//	m := mail.NewConsole(mail.ConsoleOptions{Logger: logging.Module(logger, "mail")})
//	err := m.Send(ctx, mail.Message{To: "ada@example.com", Subject: "Welcome", Text: "..."})
//
// Sending is slow and can fail, so never send inline in a request: enqueue a
// job whose handler calls Send.
package mail

import (
	"context"
	"log/slog"
)

// Message is one email. Text is required; HTML is an optional alternative
// for clients that show it.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Mailer sends a message. Implementations must be safe for concurrent use.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

type ConsoleOptions struct {
	Logger *slog.Logger // defaults to slog.Default()
}

// Console is a Mailer for development: it logs each message, body included,
// instead of sending it, so links in emails can be followed from the log.
// Never use it in production: bodies may hold secrets (reset links).
type Console struct {
	log *slog.Logger
}

func NewConsole(opts ConsoleOptions) *Console {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}

	return &Console{log: opts.Logger}
}

func (c *Console) Send(ctx context.Context, m Message) error {
	c.log.InfoContext(ctx, "mail", "to", m.To, "subject", m.Subject, "text", m.Text)

	return nil
}
