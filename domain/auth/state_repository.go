package auth

import "context"

// StateRepository defines the interface for OAuth state token storage
type StateRepository interface {
	Save(ctx context.Context, state *OAuthState) error
	FindByToken(ctx context.Context, token string) (*OAuthState, error)
	DeleteByToken(ctx context.Context, token string) error
}
