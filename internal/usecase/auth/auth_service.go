package usecase

import (
	"context"
	"github.com/golang-gosu/clear-skeleton/internal/domain/user"
	userToken "github.com/golang-gosu/clear-skeleton/internal/domain/user/token"
	"time"
)

type AuthService interface {
	Register(ctx context.Context, username, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (userToken.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (userToken.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	userRepo    domain.UserRepository
	tokenPrv    userToken.Provider
	refreshRepo userToken.RefreshTokenRepository
	hashSvc     Hasher
}

func NewAuthService(
	u domain.UserRepository,
	t userToken.Provider,
	r userToken.RefreshTokenRepository,
	h Hasher,
) AuthService {
	return &authService{userRepo: u, tokenPrv: t, refreshRepo: r, hashSvc: h}
}

func (s *authService) Register(ctx context.Context, username, email, password string) (*domain.User, error) {
	if _, err := s.userRepo.FindByEmail(ctx, email); err == nil {
		return nil, domain.ErrEmailAlreadyInUse
	}

	hash, err := s.hashSvc.Hash(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		IsActive:     true,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (userToken.TokenPair, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return userToken.TokenPair{}, domain.ErrInvalidCredentials
	}

	if err := s.hashSvc.Compare(user.PasswordHash, password); err != nil {
		return userToken.TokenPair{}, domain.ErrInvalidCredentials
	}

	return s.issueTokens(ctx, user.ID)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (userToken.TokenPair, error) {
	rt, err := s.refreshRepo.Find(ctx, refreshToken)
	if err != nil {
		return userToken.TokenPair{}, userToken.ErrInvalidRefreshToken
	}
	if time.Now().After(rt.ExpiresAt) {
		_ = s.refreshRepo.Delete(ctx, refreshToken)
		return userToken.TokenPair{}, userToken.ErrRefreshTokenExpired
	}
	// rotate
	_ = s.refreshRepo.Delete(ctx, refreshToken)
	newPair, err := s.issueTokens(ctx, rt.UserID)
	if err != nil {
		return userToken.TokenPair{}, err
	}

	return newPair, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.refreshRepo.Delete(ctx, refreshToken)
}

func (s *authService) issueTokens(ctx context.Context, userID int) (userToken.TokenPair, error) {
	access, err := s.tokenPrv.GenerateAccess(userID)
	if err != nil {
		return userToken.TokenPair{}, err
	}

	refresh, err := s.tokenPrv.GenerateRefresh()
	if err != nil {
		return userToken.TokenPair{}, err
	}

	rt := &userToken.RefreshToken{
		Token:     refresh,
		UserID:    userID,
		ExpiresAt: time.Now().UTC().Add(s.tokenPrv.RefreshTTL()),
	}
	if err := s.refreshRepo.Save(ctx, rt); err != nil {
		return userToken.TokenPair{}, err
	}

	return userToken.TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}
