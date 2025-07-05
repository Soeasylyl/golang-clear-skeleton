package email

import (
	"context"

	"github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/golang-gosu/clear-skeleton/internal/infrastructure/messaging/queue"
	"log"
)

type Sender struct {
	pool  *SMTPPool
	queue *queue.InMemory[domain.EmailTask]
}

func NewSender(pool *SMTPPool, q *queue.InMemory[domain.EmailTask], workers int) domain.EmailSender {
	s := &Sender{pool, q}
	for i := 0; i < workers; i++ {
		go func() {
			for task := range q.Tasks() {
				if err := pool.Send(task.To, task.Subject, task.Body); err != nil {
					log.Printf("email send err: %v", err)
				}
			}
		}()
	}
	return s
}

func (s *Sender) Enqueue(ctx context.Context, task domain.EmailTask) error {
	return s.queue.Enqueue(ctx, task)
}
