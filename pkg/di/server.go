package di

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/internal/delivery/http"
	domain "github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/golang-gosu/clear-skeleton/internal/infrastructure/messaging/email"
	"github.com/golang-gosu/clear-skeleton/internal/infrastructure/messaging/queue"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouter(
	cfg *config.Config,
	db *pgxpool.Pool,
) *gin.Engine {
	s := newSMTPPool(cfg)
	rr := http.NewRouteRegistrar(cfg, db, s)
	http.RegisterMiddlewares(rr.Router)
	http.RegisterRoutes(rr)
	return rr.Router
}

func newSMTPPool(cfg *config.Config) domain.EmailSender {
	smtpPool, err := email.NewSMTPPool(
		cfg.SMTP.Host,
		cfg.SMTP.Port,
		cfg.SMTP.PoolSize,
		cfg.SMTP.User,
		cfg.SMTP.Pass,
		cfg.SMTP.From,
	)
	if err != nil {
		panic(fmt.Sprintf("warning: SMTP pool init failed: %v, emails will be dropped", err))
		return email.NewNoopSender()
	}

	emailQueue := queue.NewInMemory[domain.EmailTask](cfg.SMTP.QueueSize)

	return email.NewSender(smtpPool, emailQueue, cfg.SMTP.WorkerCount)
}
