package auth

import (
	"crypto/rand"
	"encoding/base64"
	"time"
)

// OAuthState represents a CSRF protection token for OAuth flow
type OAuthState struct {
	Token     string
	UserID    string    // Optional: for linking guest accounts
	ExpiresAt time.Time
}

// NewOAuthState creates a new OAuth state token
func NewOAuthState(userID string) (*OAuthState, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}

	return &OAuthState{
		Token:     base64.URLEncoding.EncodeToString(b),
		UserID:    userID,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}, nil
}
