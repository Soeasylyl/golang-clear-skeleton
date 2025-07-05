package queue

import (
	"context"
	"fmt"
	"time"
)

type InMemory[T Task] struct {
	tasks chan T
}

func NewInMemory[T Task](size int) *InMemory[T] {
	return &InMemory[T]{tasks: make(chan T, size)}
}

func (q *InMemory[T]) Enqueue(ctx context.Context, item T) error {
	select {
	case q.tasks <- item:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second):
		return fmt.Errorf("queue full")
	}
}

func (q *InMemory[T]) Tasks() <-chan T {
	return q.tasks
}
