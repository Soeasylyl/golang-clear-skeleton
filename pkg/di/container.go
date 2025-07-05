package di

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	Config *config.Config
	DB     *pgxpool.Pool
	Server *gin.Engine
}

func BuildContainer(cfg *config.Config) *Container {
	db := InitDatabase(cfg)
	c := &Container{
		Config: cfg,
		DB:     db,
	}

	c.Server = InitRouter(cfg, db)

	return c
}
