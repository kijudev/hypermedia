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
