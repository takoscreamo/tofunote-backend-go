package auth

import (
	"testing"
	"time"
)

func TestNewOAuthState(t *testing.T) {
	tests := []struct {
		name   string
		userID string
	}{
		{
			name:   "新規OAuthログイン用（userIDなし）",
			userID: "",
		},
		{
			name:   "ゲストリンク用（userID付き）",
			userID: "test-user-id-123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state, err := NewOAuthState(tt.userID)
			if err != nil {
				t.Fatalf("NewOAuthState() error = %v", err)
			}

			// Tokenが生成されていること
			if state.Token == "" {
				t.Error("Token is empty")
			}

			// Tokenが十分な長さであること（base64エンコード後）
			if len(state.Token) < 40 {
				t.Errorf("Token length = %d, want >= 40", len(state.Token))
			}

			// UserIDが正しく設定されていること
			if state.UserID != tt.userID {
				t.Errorf("UserID = %v, want %v", state.UserID, tt.userID)
			}

			// ExpiresAtが未来の時刻であること
			if !state.ExpiresAt.After(time.Now()) {
				t.Error("ExpiresAt should be in the future")
			}

			// ExpiresAtが約10分後であること（誤差1秒許容）
			expectedExpiry := time.Now().Add(10 * time.Minute)
			diff := state.ExpiresAt.Sub(expectedExpiry)
			if diff < -time.Second || diff > time.Second {
				t.Errorf("ExpiresAt = %v, want ~10 minutes from now", state.ExpiresAt)
			}
		})
	}
}

func TestNewOAuthState_UniqueTokens(t *testing.T) {
	// 複数回生成して、異なるトークンが生成されることを確認
	tokens := make(map[string]bool)
	for i := 0; i < 100; i++ {
		state, err := NewOAuthState("")
		if err != nil {
			t.Fatalf("NewOAuthState() error = %v", err)
		}

		if tokens[state.Token] {
			t.Errorf("Duplicate token generated: %s", state.Token)
		}
		tokens[state.Token] = true
	}

	if len(tokens) != 100 {
		t.Errorf("Expected 100 unique tokens, got %d", len(tokens))
	}
}
