package domain

import (
	"context"
	"time"
)

type PasswordReset struct {
	ID        string
	UserID    int
	Token     string
	CreatedAt time.Time
	ExpiresAt time.Time
	Used      bool
}

type PasswordResetRepository interface {
	Create(ctx context.Context, pr *PasswordReset) error
	FindByToken(ctx context.Context, token string) (*PasswordReset, error)
	MarkUsed(ctx context.Context, id string) error
}
