package modules

import (
	"github.com/golang-gosu/clear-skeleton/internal/config"
	auth "github.com/golang-gosu/clear-skeleton/internal/delivery/http/auth/handlers"
	"github.com/golang-gosu/clear-skeleton/internal/infrastructure/persistence/postgres"
	usecase "github.com/golang-gosu/clear-skeleton/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitAuthHander(cfg *config.Config, db *pgxpool.Pool) *auth.Auth {
	//init Repo
	rtRepo := postgres.NewRefreshTokenRepo(db)
	userRepo := postgres.NewUserRepo(db)

	//init srv
	tokenProv := usecase.NewJWTProvider(cfg.JWT)
	hashSrv := usecase.NewBcryptHasher()
	authSvc := usecase.NewAuthService(userRepo, tokenProv, rtRepo, hashSrv)

	return auth.NewAuthHandler(authSvc)
}
