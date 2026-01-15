package usecases

import (
	"context"
	"fmt"
	"time"

	"tofunote-backend/domain/auth"
	"tofunote-backend/domain/user"
	"tofunote-backend/infra/oauth"

	"github.com/cmackenzie1/go-uuid"
)

// OAuthLoginUsecase handles OAuth login flow
type OAuthLoginUsecase struct {
	userRepo        user.Repository
	stateRepo       auth.StateRepository
	providerFactory oauth.ProviderFactoryInterface
}

// NewOAuthLoginUsecase creates a new OAuth login use case
func NewOAuthLoginUsecase(
	userRepo user.Repository,
	stateRepo auth.StateRepository,
	providerFactory oauth.ProviderFactoryInterface,
) *OAuthLoginUsecase {
	return &OAuthLoginUsecase{
		userRepo:        userRepo,
		stateRepo:       stateRepo,
		providerFactory: providerFactory,
	}
}

// InitiateOAuth generates OAuth URL and state token
func (uc *OAuthLoginUsecase) InitiateOAuth(ctx context.Context, providerName string) (string, error) {
	provider, err := uc.providerFactory.GetProvider(providerName)
	if err != nil {
		return "", err
	}

	// Create state token for CSRF protection
	state, err := auth.NewOAuthState("")
	if err != nil {
		return "", fmt.Errorf("state token生成失敗: %w", err)
	}

	// Save state token
	if err := uc.stateRepo.Save(ctx, state); err != nil {
		return "", fmt.Errorf("state token保存失敗: %w", err)
	}

	// Generate OAuth URL
	return provider.GetAuthURL(state.Token), nil
}

// CompleteOAuth handles OAuth callback and user creation/login
func (uc *OAuthLoginUsecase) CompleteOAuth(
	ctx context.Context,
	providerName, code, stateToken string,
) (*user.User, error) {
	// 1. Verify state token (CSRF protection)
	_, err := uc.stateRepo.FindByToken(ctx, stateToken)
	if err != nil {
		return nil, fmt.Errorf("無効または期限切れのstate token: %w", err)
	}

	// Delete state token (one-time use)
	defer uc.stateRepo.DeleteByToken(ctx, stateToken)

	// 2. Get provider
	provider, err := uc.providerFactory.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	// 3. Exchange code for tokens
	tokens, err := provider.ExchangeCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("コード交換失敗: %w", err)
	}

	// 4. Verify ID token and extract claims
	claims, err := provider.VerifyIDToken(ctx, tokens.IDToken)
	if err != nil {
		return nil, fmt.Errorf("IDトークン検証失敗: %w", err)
	}

	// 5. Find existing user
	existingUser, _ := uc.userRepo.FindByProviderId(ctx, providerName, claims.Subject)
	if existingUser != nil {
		// Returning user
		return existingUser, nil
	}

	// 6. Create new user
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("UUID生成失敗: %w", err)
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("リフレッシュトークン生成失敗: %w", err)
	}

	newUser := &user.User{
		ID:           id.String(),
		Nickname:     claims.Name,
		Provider:     providerName,
		ProviderID:   claims.Subject,
		IsGuest:      false,
		RefreshToken: refreshToken,
		CreatedAt:    time.Now(),
	}

	if err := uc.userRepo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("ユーザー作成失敗: %w", err)
	}

	return newUser, nil
}
