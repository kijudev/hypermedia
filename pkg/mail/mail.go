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

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

type Mailer interface {
	Send(ctx context.Context, m Message) error
}

type ConsoleOptions struct {
	Logger *slog.Logger
}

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
