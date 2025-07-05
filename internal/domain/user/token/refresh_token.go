package domain

import (
	"context"
	"errors"
	"time"
)

type RefreshToken struct {
	Token     string
	UserID    int
	ExpiresAt time.Time
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, token *RefreshToken) error
	Find(ctx context.Context, token string) (*RefreshToken, error)
	Delete(ctx context.Context, token string) error
	//DeleteByUser(userID int) error
}

var (
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
)
