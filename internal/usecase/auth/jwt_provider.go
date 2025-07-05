package usecase

import (
	"fmt"
	"github.com/golang-gosu/clear-skeleton/internal/config"
	"github.com/golang-gosu/clear-skeleton/internal/domain/user/token"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type jwtProvider struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJWTProvider(cfg config.JWTConfig) domain.Provider {
	return &jwtProvider{
		secret:     []byte(cfg.Secret),
		accessTTL:  cfg.Expiry,
		refreshTTL: cfg.RefreshExpiry,
	}
}

func (j *jwtProvider) RefreshTTL() time.Duration {
	return j.refreshTTL
}

func (j *jwtProvider) GenerateAccess(userID int) (string, error) {
	now := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   fmt.Sprint(userID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(j.accessTTL)),
	}
	withClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return withClaims.SignedString(j.secret)
}

func (j *jwtProvider) GenerateRefresh() (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshTTL)),
	}
	withClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return withClaims.SignedString(j.secret)
}
