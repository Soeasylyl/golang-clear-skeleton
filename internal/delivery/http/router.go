package http

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/internal/delivery/http/middleware"
	domain "github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/golang-gosu/clear-skeleton/pkg/di/modules"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RouteRegistrar struct {
	Router      *gin.Engine
	Cfg         *config.Config
	DB          *pgxpool.Pool
	EmailSender domain.EmailSender
}

func NewRouteRegistrar(
	cfg *config.Config,
	db *pgxpool.Pool,
	emailSender domain.EmailSender,
) *RouteRegistrar {
	return &RouteRegistrar{
		Router:      gin.Default(),
		Cfg:         cfg,
		DB:          db,
		EmailSender: emailSender,
	}
}

func RegisterMiddlewares(r *gin.Engine) {
	r.Use(middleware.Language())
	// r.Use(middleware.Auth()) и т.д.
}

func RegisterRoutes(rr *RouteRegistrar) *gin.Engine {
	rr.Router.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })

	authGroup := rr.Router.Group("/auth")
	{
		authH := modules.InitAuthHandler(rr.Cfg, rr.DB)
		authGroup.POST("/register", authH.Register)
		authGroup.POST("/login", authH.Login)
		authGroup.POST("/refresh", authH.Refresh)
		authGroup.POST("/logout", authH.Logout)
	}
	resetGroup := rr.Router.Group("/password-reset")
	{
		prH := modules.InitPasswordResetHandler(rr.Cfg, rr.DB, rr.EmailSender)
		resetGroup.POST("/request", prH.Request)
		resetGroup.POST("/confirm", prH.Confirm)
	}

	return rr.Router
}
