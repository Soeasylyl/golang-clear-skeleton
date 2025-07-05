package app

import (
	"context"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/pkg/di"
	"log"
	"os/signal"
	"syscall"
)

type Application struct {
	cfg       *config.Config
	container *di.Container
}

func New() *Application {
	return &Application{}
}

func (a *Application) Init() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	container := di.BuildContainer(cfg)

	a.cfg = cfg
	a.container = container

	return nil
}

func (a *Application) Run() {
	// graceful shutdown context
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("Server starting on port %s", a.cfg.App.Port)

	go func() {
		if err := a.container.Server.Run(":" + a.cfg.App.Port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down gracefully...")
	// Здесь можно добавить shutdown логики (база, почта, очередь и т.д.)
}

func (a *Application) Close() {
	if a.container != nil && a.container.DB != nil {
		a.container.DB.Close()
	}
}
