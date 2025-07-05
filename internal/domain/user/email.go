package domain

import "context"

type EmailTask struct {
	To      string
	Subject string
	Body    string
}

type EmailSender interface {
	Enqueue(ctx context.Context, task EmailTask) error
}
