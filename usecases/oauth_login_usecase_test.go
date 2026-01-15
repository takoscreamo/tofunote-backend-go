package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"tofunote-backend/domain/auth"
	"tofunote-backend/domain/user"
	"tofunote-backend/infra/oauth"
)

// Mock implementations
type mockStateRepository struct {
	states map[string]*auth.OAuthState
}

func newMockStateRepository() *mockStateRepository {
	return &mockStateRepository{
		states: make(map[string]*auth.OAuthState),
	}
}

func (m *mockStateRepository) Save(ctx context.Context, state *auth.OAuthState) error {
	m.states[state.Token] = state
	return nil
}

func (m *mockStateRepository) FindByToken(ctx context.Context, token string) (*auth.OAuthState, error) {
	state, ok := m.states[token]
	if !ok {
		return nil, errors.New("state token not found")
	}
	if time.Now().After(state.ExpiresAt) {
		return nil, errors.New("state token expired")
	}
	return state, nil
}

func (m *mockStateRepository) DeleteByToken(ctx context.Context, token string) error {
	delete(m.states, token)
	return nil
}

type mockUserRepository struct {
	users map[string]*user.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*user.User),
	}
}

func (m *mockUserRepository) FindByProviderId(ctx context.Context, provider, providerID string) (*user.User, error) {
	for _, u := range m.users {
		if u.Provider == provider && u.ProviderID == providerID {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *mockUserRepository) FindByRefreshToken(ctx context.Context, refreshToken string) (*user.User, error) {
	return nil, errors.New("not implemented")
}

func (m *mockUserRepository) Create(ctx context.Context, u *user.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (m *mockUserRepository) Update(ctx context.Context, u *user.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepository) DeleteByID(ctx context.Context, id string) error {
	delete(m.users, id)
	return nil
}

type mockOIDCProvider struct {
	authURL     string
	tokens      *oauth.OIDCTokens
	claims      *oauth.OIDCClaims
	exchangeErr error
	verifyErr   error
}

func (m *mockOIDCProvider) GetAuthURL(state string) string {
	return m.authURL + "?state=" + state
}

func (m *mockOIDCProvider) ExchangeCode(ctx context.Context, code string) (*oauth.OIDCTokens, error) {
	if m.exchangeErr != nil {
		return nil, m.exchangeErr
	}
	return m.tokens, nil
}

func (m *mockOIDCProvider) VerifyIDToken(ctx context.Context, idToken string) (*oauth.OIDCClaims, error) {
	if m.verifyErr != nil {
		return nil, m.verifyErr
	}
	return m.claims, nil
}

func (m *mockOIDCProvider) GetProviderName() string {
	return "google"
}

type mockProviderFactory struct {
	provider oauth.OIDCProvider
	err      error
}

func (m *mockProviderFactory) GetProvider(name string) (oauth.OIDCProvider, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.provider, nil
}

func TestOAuthLoginUsecase_InitiateOAuth(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()
	mockProvider := &mockOIDCProvider{
		authURL: "https://accounts.google.com/o/oauth2/v2/auth",
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLoginUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	authURL, err := uc.InitiateOAuth(ctx, "google")
	if err != nil {
		t.Fatalf("InitiateOAuth() error = %v", err)
	}

	if authURL == "" {
		t.Error("AuthURL is empty")
	}

	// state tokenが保存されていることを確認
	if len(stateRepo.states) != 1 {
		t.Errorf("Expected 1 state token, got %d", len(stateRepo.states))
	}
}

func TestOAuthLoginUsecase_CompleteOAuth_NewUser(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()

	// State tokenを事前に保存
	state := &auth.OAuthState{
		Token:     "test-state-token",
		UserID:    "",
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
			Subject:       "google-user-123",
			Email:         "test@example.com",
			EmailVerified: true,
			Name:          "Test User",
			Provider:      "google",
		},
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLoginUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	user, err := uc.CompleteOAuth(ctx, "google", "auth-code", "test-state-token")
	if err != nil {
		t.Fatalf("CompleteOAuth() error = %v", err)
	}

	if user == nil {
		t.Fatal("User is nil")
	}

	if user.Provider != "google" {
		t.Errorf("Provider = %v, want google", user.Provider)
	}

	if user.ProviderID != "google-user-123" {
		t.Errorf("ProviderID = %v, want google-user-123", user.ProviderID)
	}

	if user.IsGuest {
		t.Error("IsGuest should be false for OAuth users")
	}

	// State tokenが削除されていることを確認
	if len(stateRepo.states) != 0 {
		t.Errorf("State token should be deleted, got %d tokens", len(stateRepo.states))
	}
}

func TestOAuthLoginUsecase_CompleteOAuth_ExistingUser(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()

	// 既存ユーザーを作成
	existingUser := &user.User{
		ID:           "existing-user-id",
		Provider:     "google",
		ProviderID:   "google-user-123",
		Nickname:     "Existing User",
		IsGuest:      false,
		RefreshToken: "old-refresh-token",
		CreatedAt:    time.Now().Add(-24 * time.Hour),
	}
	userRepo.Create(context.Background(), existingUser)

	// State tokenを事前に保存
	state := &auth.OAuthState{
		Token:     "test-state-token",
		UserID:    "",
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
			Subject:  "google-user-123",
			Email:    "test@example.com",
			Name:     "Test User",
			Provider: "google",
		},
	}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLoginUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	user, err := uc.CompleteOAuth(ctx, "google", "auth-code", "test-state-token")
	if err != nil {
		t.Fatalf("CompleteOAuth() error = %v", err)
	}

	// 既存ユーザーが返されること
	if user.ID != existingUser.ID {
		t.Errorf("User ID = %v, want %v", user.ID, existingUser.ID)
	}
}

func TestOAuthLoginUsecase_CompleteOAuth_InvalidStateToken(t *testing.T) {
	stateRepo := newMockStateRepository()
	userRepo := newMockUserRepository()
	mockProvider := &mockOIDCProvider{}
	providerFactory := &mockProviderFactory{provider: mockProvider}

	uc := NewOAuthLoginUsecase(userRepo, stateRepo, providerFactory)
	ctx := context.Background()

	_, err := uc.CompleteOAuth(ctx, "google", "auth-code", "invalid-state-token")
	if err == nil {
		t.Error("Expected error for invalid state token, got nil")
	}
}
