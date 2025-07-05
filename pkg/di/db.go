package di

import (
	"context"

	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"time"
)

func InitDatabase(cfg *config.Config) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pgConfig, err := pgxpool.ParseConfig(cfg.Database.URL)
	if err != nil {
		log.Fatalf("unable to parse db config: %v", err)
	}
	pgConfig.MaxConns = int32(cfg.Database.MaxConns)

	db, err := pgxpool.NewWithConfig(ctx, pgConfig)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	return db
}
