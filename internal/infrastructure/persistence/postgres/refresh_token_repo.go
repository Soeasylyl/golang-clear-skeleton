package postgres

import (
	"context"
	"github.com/golang-gosu/clear-skeleton/internal/domain/user/token"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepo struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepo(db *pgxpool.Pool) *RefreshTokenRepo {
	return &RefreshTokenRepo{db: db}
}

func (r *RefreshTokenRepo) Save(ctx context.Context, t *domain.RefreshToken) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO refresh_tokens(token,user_id,expires_at) VALUES($1,$2,$3)`,
		t.Token, t.UserID, t.ExpiresAt,
	)
	return err
}

func (r *RefreshTokenRepo) Find(ctx context.Context, token string) (*domain.RefreshToken, error) {
	rt := &domain.RefreshToken{}
	err := r.db.QueryRow(ctx,
		`SELECT token,user_id,expires_at FROM refresh_tokens WHERE token=$1`, token,
	).Scan(&rt.Token, &rt.UserID, &rt.ExpiresAt)
	return rt, err
}

func (r *RefreshTokenRepo) Delete(ctx context.Context, token string) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM refresh_tokens WHERE token=$1`, token,
	)
	return err
}

//func (r *RefreshTokenRepo) DeleteByUser(ctx context.Context, userID int) error {
//	_, err := r.db.Exec(ctx,
//		`DELETE FROM refresh_tokens WHERE user_id = $1`, userID,
//	)
//	return err
//}
