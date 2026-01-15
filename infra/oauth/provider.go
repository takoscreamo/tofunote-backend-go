package oauth

import "context"

// OIDCProvider represents a generic OIDC provider interface
type OIDCProvider interface {
	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*OIDCTokens, error)
	VerifyIDToken(ctx context.Context, idToken string) (*OIDCClaims, error)
	GetProviderName() string
}

// ProviderFactoryInterface defines methods for getting OIDC providers
type ProviderFactoryInterface interface {
	GetProvider(name string) (OIDCProvider, error)
}

// OIDCTokens represents tokens returned by OAuth provider
type OIDCTokens struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresIn    int
}

// OIDCClaims represents standardized OIDC claims
type OIDCClaims struct {
	Subject       string // Unique user ID from provider (sub claim)
	Email         string
	EmailVerified bool
	Name          string
	Picture       string
	Provider      string // "google", "apple", "line", "github"
}
