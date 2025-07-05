package queue

import "context"

type Task interface{}

type Queue[T Task] interface {
	Enqueue(ctx context.Context, item T) error
}
