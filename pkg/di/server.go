package di

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/internal/delivery/http"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouter(
	cfg *config.Config,
	db *pgxpool.Pool,
) *gin.Engine {
	rr := http.NewRouteRegistrar(cfg, db)
	http.RegisterMiddlewares(rr.Router)
	http.RegisterRoutes(rr)
	return rr.Router
}
