package modules

import (
	"github.com/golang-gosu/clear-skeleton/internal/config"
	auth "github.com/golang-gosu/clear-skeleton/internal/delivery/http/auth/handlers"
	domain "github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/golang-gosu/clear-skeleton/internal/infrastructure/persistence/postgres/user"
	usecase "github.com/golang-gosu/clear-skeleton/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitPasswordResetHandler(
	cfg *config.Config,
	db *pgxpool.Pool,
	emailSender domain.EmailSender,
) *auth.PasswordResetHandler {
	//init Repo
	userRepo := user.NewUserRepo(db)
	prRepo := user.NewPasswordResetRepo(db)

	//init srv
	pasResSvc := usecase.NewPasswordResetService(userRepo, prRepo, emailSender, cfg.PasswordReset.TTL)

	return auth.NewPasswordResetHandler(pasResSvc, cfg.PasswordReset.FrontendURL)
}
