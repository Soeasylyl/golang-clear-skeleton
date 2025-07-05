package http

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/internal/delivery/http/middleware"
	"github.com/golang-gosu/clear-skeleton/pkg/di/modules"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RouteRegistrar struct {
	Router *gin.Engine
	Cfg    *config.Config
	DB     *pgxpool.Pool
	//EmailSvc email.Service
}

func NewRouteRegistrar(
	cfg *config.Config,
	db *pgxpool.Pool,
	// emailSvc email.Service,
) *RouteRegistrar {
	return &RouteRegistrar{
		Router: gin.Default(),
		Cfg:    cfg,
		DB:     db,
		//EmailSvc: emailSvc,
	}
}

func RegisterMiddlewares(r *gin.Engine) {
	r.Use(middleware.Language())
	// r.Use(middleware.Auth()) и т.д.
}

func RegisterRoutes(rr *RouteRegistrar) *gin.Engine {
	rr.Router.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })

	authPrefix := rr.Router.Group("/auth")
	{
		authH := modules.InitAuthHander(rr.Cfg, rr.DB)
		authPrefix.POST("/register", authH.Register)
		authPrefix.POST("/login", authH.Login)
		authPrefix.POST("/refresh", authH.Refresh)
		authPrefix.POST("/logout", authH.Logout)

		//authPrefix.POST("/password-reset/request", h.PReset.Request)
		//authPrefix.POST("/password-reset/confirm", h.PReset.Confirm)
	}

	return rr.Router
}
