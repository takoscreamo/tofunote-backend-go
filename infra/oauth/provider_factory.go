package oauth

import (
	"context"
	"fmt"
)

// ProviderFactory creates and manages OIDC providers
type ProviderFactory struct {
	providers map[string]OIDCProvider
}

// NewProviderFactory creates a new provider factory with all configured providers
func NewProviderFactory(ctx context.Context) (*ProviderFactory, error) {
	factory := &ProviderFactory{
		providers: make(map[string]OIDCProvider),
	}

	// Initialize Google provider
	googleProvider, err := NewGoogleOIDCProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("Google provider初期化失敗: %w", err)
	}
	factory.providers["google"] = googleProvider

	// Future providers can be added here:
	// appleProvider, err := NewAppleOIDCProvider(ctx)
	// if err != nil {
	//     return nil, fmt.Errorf("Apple provider初期化失敗: %w", err)
	// }
	// factory.providers["apple"] = appleProvider

	return factory, nil
}

// GetProvider returns the OIDC provider for the given name
func (f *ProviderFactory) GetProvider(name string) (OIDCProvider, error) {
	provider, ok := f.providers[name]
	if !ok {
		return nil, fmt.Errorf("プロバイダー %s は未サポート", name)
	}
	return provider, nil
}
