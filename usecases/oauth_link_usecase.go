package usecases

import (
	"context"
	"fmt"

	"tofunote-backend/domain/auth"
	"tofunote-backend/domain/user"
	"tofunote-backend/infra/oauth"
)

// OAuthLinkUsecase handles linking guest accounts to OAuth providers
type OAuthLinkUsecase struct {
	userRepo        user.Repository
	stateRepo       auth.StateRepository
	providerFactory oauth.ProviderFactoryInterface
}

// NewOAuthLinkUsecase creates a new OAuth link use case
func NewOAuthLinkUsecase(
	userRepo user.Repository,
	stateRepo auth.StateRepository,
	providerFactory oauth.ProviderFactoryInterface,
) *OAuthLinkUsecase {
	return &OAuthLinkUsecase{
		userRepo:        userRepo,
		stateRepo:       stateRepo,
		providerFactory: providerFactory,
	}
}

// InitiateLinking starts OAuth flow for linking guest account
func (uc *OAuthLinkUsecase) InitiateLinking(ctx context.Context, userID, providerName string) (string, error) {
	// 1. Verify user exists and is a guest
	existingUser, err := uc.userRepo.FindByID(ctx, userID)
	if err != nil || existingUser == nil {
		return "", fmt.Errorf("ユーザーが見つかりません")
	}

	if !existingUser.IsGuest {
		return "", fmt.Errorf("ゲストユーザーではないためリンクできません")
	}

	// 2. Get provider
	provider, err := uc.providerFactory.GetProvider(providerName)
	if err != nil {
		return "", err
	}

	// 3. Create state token with userID for linking
	state, err := auth.NewOAuthState(userID)
	if err != nil {
		return "", fmt.Errorf("state token生成失敗: %w", err)
	}

	if err := uc.stateRepo.Save(ctx, state); err != nil {
		return "", fmt.Errorf("state token保存失敗: %w", err)
	}

	// 4. Generate OAuth URL
	return provider.GetAuthURL(state.Token), nil
}

// CompleteLinking completes OAuth flow and links guest account
func (uc *OAuthLinkUsecase) CompleteLinking(
	ctx context.Context,
	providerName, code, stateToken string,
) (*user.User, error) {
	// 1. Verify state token
	savedState, err := uc.stateRepo.FindByToken(ctx, stateToken)
	if err != nil {
		return nil, fmt.Errorf("無効または期限切れのstate token: %w", err)
	}

	if savedState.UserID == "" {
		return nil, fmt.Errorf("state tokenにユーザーIDがありません")
	}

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

	// 4. Verify ID token
	claims, err := provider.VerifyIDToken(ctx, tokens.IDToken)
	if err != nil {
		return nil, fmt.Errorf("IDトークン検証失敗: %w", err)
	}

	// 5. Check if provider account already linked to another user
	existingProviderUser, _ := uc.userRepo.FindByProviderId(ctx, providerName, claims.Subject)
	if existingProviderUser != nil {
		return nil, fmt.Errorf("この%sアカウントは既に別ユーザーにリンク済みです", providerName)
	}

	// 6. Update guest user with provider info
	guestUser, err := uc.userRepo.FindByID(ctx, savedState.UserID)
	if err != nil || guestUser == nil {
		return nil, fmt.Errorf("ゲストユーザーが見つかりません")
	}

	guestUser.Provider = providerName
	guestUser.ProviderID = claims.Subject
	guestUser.IsGuest = false
	guestUser.Nickname = claims.Name

	if err := uc.userRepo.Update(ctx, guestUser); err != nil {
		return nil, fmt.Errorf("アカウントリンク失敗: %w", err)
	}

	return guestUser, nil
}
