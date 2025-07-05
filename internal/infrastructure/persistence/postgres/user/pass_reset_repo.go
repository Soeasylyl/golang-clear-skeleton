package user

import (
	"context"

	"github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PasswordResetRepo struct {
	db *pgxpool.Pool
}

func NewPasswordResetRepo(db *pgxpool.Pool) *PasswordResetRepo {
	return &PasswordResetRepo{db}
}

func (r *PasswordResetRepo) Create(ctx context.Context, pr *domain.PasswordReset) error {
	_, err := r.db.Exec(ctx, `
        INSERT INTO password_resets (user_id, token, expires_at)
        VALUES ($1, $2, $3)`,
		pr.UserID, pr.Token, pr.ExpiresAt,
	)
	return err
}

func (r *PasswordResetRepo) FindByToken(ctx context.Context, token string) (*domain.PasswordReset, error) {
	pr := &domain.PasswordReset{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, token, created_at, expires_at, used FROM password_resets WHERE token=$1`,
		token,
	).Scan(&pr.ID, &pr.UserID, &pr.Token, &pr.CreatedAt, &pr.ExpiresAt, &pr.Used)
	return pr, err
}

func (r *PasswordResetRepo) MarkUsed(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `
        UPDATE password_resets
           SET used = TRUE
         WHERE id = $1`, id,
	)
	return err
}
