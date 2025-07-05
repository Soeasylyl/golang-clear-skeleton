package auth

import (
	domain "github.com/golang-gosu/clear-skeleton/internal/domain/user"
)

type RegisterResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func NewRegisterResponse(user *domain.User) RegisterResponse {
	return RegisterResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}
}
