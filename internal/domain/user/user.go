package domain

import (
	"context"
	"errors"
	"time"
)

type User struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) error
	UpdatePassword(ctx context.Context, userID int, newHash string) error
}

var ErrUserNotFound = errors.New("user not found")
var ErrEmailAlreadyInUse = errors.New("email already in use")
var ErrInvalidCredentials = errors.New("invalid credentials")
