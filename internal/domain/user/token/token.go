package domain

import "time"

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// Provider defines methods to generate and validate tokens
type Provider interface {
	GenerateAccess(userID int) (string, error)
	GenerateRefresh() (string, error)
	RefreshTTL() time.Duration
}
