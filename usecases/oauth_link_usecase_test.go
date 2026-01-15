package usecases

import (
	"context"
	"testing"
	"time"

	"tofunote-backend/domain/auth"
	"tofunote-backend/domain/user"
	"tofunote-backend/infra/oauth"
)

func TestOAuthLinkUsecase_InitiateLinking(t *testing.T) {
	tests := []struct {
		name        string
		user        *user.User
		wantErr     bool
		errContains string
	}{
		{
			name: "正常系：ゲストユーザーのリンク開始",
			user: &user.User{
				ID:       "guest-user-123",
				Nickname: "Guest",
				IsGuest:  true,
			},
			wantErr: false,
		},
		{
			name: "異常系：非ゲストユーザーはリンク不可",
			user: &user.User{
				ID:         "oauth-user-456",
				Nickname:   "OAuth User",
				IsGuest:    false,
				Provider:   "google",
				ProviderID: "google-123",
			},
			wantErr:     true,
			errContains: "ゲストユーザーではない",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stateRepo := newMockStateRepository()
			userRepo := newMockUserRepository()
			mockProvider := &mockOIDCProvider{
				authURL: "https://accounts.google.com/o/oauth2/v2/auth",
			}
			providerFactory := &mockProviderFactory{provider: mockProvider}

			// ユーザーを作成
			userRepo.Create(context.Background(), tt.user)

			uc := NewOAuthLinkUsecase(userRepo, stateRepo, providerFactory)
			ctx := context.Background()

			authURL, err := uc.InitiateLinking(ctx, tt.user.ID, "google")

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("InitiateLinking() error = %v", err)
			}

			if authURL == "" {
				t.Error("AuthURL is empty")
			}

			// State tokenが保存されていることを確認
			if len(stateRepo.states) != 1 {
				t.Errorf("Expected 1 state token, got %d", len(stateRepo.states))
			}

			// State tokenにUserIDが含まれていることを確認
			for _, state := range stateRepo.states {
				if state.UserID != tt.user.ID {
					t.Errorf("State UserID = %v, want %v", state.UserID, tt.user.ID)
				}
			}
		})
	}
}

func TestOAuthLinkUsecase_CompleteLinking(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()

	// ゲストユーザーを作成
	guestUser := &user.User{
		ID:           "guest-user-789",
		Nickname:     "Guest User",
		IsGuest:      true,
		RefreshToken: "guest-refresh-token",
		CreatedAt:    time.Now().Add(-7 * 24 * time.Hour), // 7日前に作成
	}
	userRepo.Create(context.Background(), guestUser)

	// State tokenを事前に保存（UserID付き）
	state := &auth.OAuthState{
		Token:     "link-state-token",
		UserID:    guestUser.ID,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	stateRepo.Save(context.Background(), state)

	mockProvider := &mockOIDCProvider{
		tokens: &oauth.OIDCTokens{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
			IDToken:      "id-token",
		},
		claims: &oauth.OIDCClaims{
			Subject:  "google-user-new-123",
			Email:    "newuser@example.com",
			Name:     "New Google User",
			Provider: "google",
		},
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLinkUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	user, err := uc.CompleteLinking(ctx, "google", "auth-code", "link-state-token")
	if err != nil {
		t.Fatalf("CompleteLinking() error = %v", err)
	}

	// ユーザーがOAuthアカウントにリンクされていることを確認
	if user.ID != guestUser.ID {
		t.Errorf("User ID changed: got %v, want %v", user.ID, guestUser.ID)
	}

	if user.Provider != "google" {
		t.Errorf("Provider = %v, want google", user.Provider)
	}

	if user.ProviderID != "google-user-new-123" {
		t.Errorf("ProviderID = %v, want google-user-new-123", user.ProviderID)
	}

	if user.IsGuest {
		t.Error("IsGuest should be false after linking")
	}

	if user.Nickname != "New Google User" {
		t.Errorf("Nickname = %v, want New Google User", user.Nickname)
	}

	// State tokenが削除されていることを確認
	if len(stateRepo.states) != 0 {
		t.Errorf("State token should be deleted, got %d tokens", len(stateRepo.states))
	}
}

func TestOAuthLinkUsecase_CompleteLinking_AlreadyLinked(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()

	// 既にリンク済みのユーザーを作成
	existingLinkedUser := &user.User{
		ID:         "already-linked-user",
		Provider:   "google",
		ProviderID: "google-user-456",
		Nickname:   "Already Linked",
		IsGuest:    false,
	}
	userRepo.Create(context.Background(), existingLinkedUser)

	// リンクしようとしているゲストユーザー
	guestUser := &user.User{
		ID:      "guest-user-999",
		IsGuest: true,
	}
	userRepo.Create(context.Background(), guestUser)

	// State tokenを事前に保存
	state := &auth.OAuthState{
		Token:     "link-state-token",
		UserID:    guestUser.ID,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	stateRepo.Save(context.Background(), state)

	// 既にリンク済みのプロバイダーアカウントを使おうとする
	mockProvider := &mockOIDCProvider{
		tokens: &oauth.OIDCTokens{
			IDToken: "id-token",
		},
		claims: &oauth.OIDCClaims{
			Subject:  "google-user-456", // 既存ユーザーと同じProviderID
			Provider: "google",
		},
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLinkUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	_, err := uc.CompleteLinking(ctx, "google", "auth-code", "link-state-token")
	if err == nil {
		t.Error("Expected error for already linked provider account, got nil")
	}
}

func TestOAuthLinkUsecase_CompleteLinking_MissingUserID(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()

	// State tokenにUserIDがない場合（通常のOAuthログイン用のstate）
	state := &auth.OAuthState{
		Token:     "no-userid-state-token",
		UserID:    "", // UserIDなし
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	stateRepo.Save(context.Background(), state)

	mockProvider := &mockOIDCProvider{
		tokens: &oauth.OIDCTokens{IDToken: "id-token"},
		claims: &oauth.OIDCClaims{Subject: "google-123", Provider: "google"},
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLinkUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	_, err := uc.CompleteLinking(ctx, "google", "auth-code", "no-userid-state-token")
	if err == nil {
		t.Error("Expected error for state token without UserID, got nil")
	}
}
