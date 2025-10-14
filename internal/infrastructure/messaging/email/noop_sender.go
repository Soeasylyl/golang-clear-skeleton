package email

import (
	"clear-skeleton/internal/domain/user"
	"context"
)

type noopSender struct{}

func NewNoopSender() domain.EmailSender {
	return &noopSender{}
}

// mock Enqueue
func (n *noopSender) Enqueue(ctx context.Context, task domain.EmailTask) error {
	return nil
}
