package modules

import (
	"clear-skeleton/internal/config"
	auth "clear-skeleton/internal/delivery/http/auth/handlers"
	domain "clear-skeleton/internal/domain/user"
	"clear-skeleton/internal/infrastructure/persistence/postgres/user"
	usecase "clear-skeleton/internal/usecase/auth"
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
