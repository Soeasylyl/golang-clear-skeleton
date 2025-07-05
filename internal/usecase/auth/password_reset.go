package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/golang-gosu/clear-skeleton/internal/domain/user"
)

type PasswordResetService interface {
	Request(ctx context.Context, email, baseURL string) error
	Confirm(ctx context.Context, token, newHash string) error
}

type PasswordResetSrv struct {
	users  domain.UserRepository
	resets domain.PasswordResetRepository
	emails domain.EmailSender
	ttl    time.Duration
}

func NewPasswordResetService(
	users domain.UserRepository,
	resets domain.PasswordResetRepository,
	emails domain.EmailSender,
	ttl time.Duration,
) PasswordResetService {
	return &PasswordResetSrv{users, resets, emails, ttl}
}

func (s *PasswordResetSrv) Request(ctx context.Context, email, baseURL string) error {
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	// генерим токен
	b := make([]byte, 32)
	rand.Read(b)
	token := base64.URLEncoding.EncodeToString(b)

	pr := &domain.PasswordReset{
		UserID:    u.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.ttl),
	}
	if err := s.resets.Create(ctx, pr); err != nil {
		return err
	}
	link := baseURL + "/auth/password-reset/confirm?token=" + token
	return s.emails.Enqueue(ctx, domain.EmailTask{
		To:      u.Email,
		Subject: "Password Reset",
		Body:    "Link: " + link,
	})
}

func (s *PasswordResetSrv) Confirm(ctx context.Context, token, newPasswordHash string) error {
	pr, err := s.resets.FindByToken(ctx, token)
	if err != nil {
		return err
	}
	if pr.Used || pr.ExpiresAt.Before(time.Now()) {
		return errors.New("token invalid or expired")
	}
	if err := s.users.UpdatePassword(ctx, pr.UserID, newPasswordHash); err != nil {
		return err
	}
	return s.resets.MarkUsed(ctx, pr.ID)
}
