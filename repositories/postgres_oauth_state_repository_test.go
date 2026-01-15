package repositories

import (
	"context"
	"testing"
	"time"

	"tofunote-backend/domain/auth"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupOAuthStateTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Migrate the schema
	if err := db.AutoMigrate(&OAuthStateModel{}); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	return db
}

func TestPostgresOAuthStateRepository_Save(t *testing.T) {
	db := setupOAuthStateTestDB(t)
	repo := NewPostgresOAuthStateRepository(db)
	ctx := context.Background()

	state := &auth.OAuthState{
		Token:     "test-token-123",
		UserID:    "user-456",
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}

	err := repo.Save(ctx, state)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// データベースに保存されているか確認
	var model OAuthStateModel
	if err := db.Where("state_token = ?", state.Token).First(&model).Error; err != nil {
		t.Fatalf("Failed to find saved state: %v", err)
	}

	if model.StateToken != state.Token {
		t.Errorf("StateToken = %v, want %v", model.StateToken, state.Token)
	}
	if model.UserID != state.UserID {
		t.Errorf("UserID = %v, want %v", model.UserID, state.UserID)
	}
}

func TestPostgresOAuthStateRepository_FindByToken(t *testing.T) {
	db := setupOAuthStateTestDB(t)
	repo := NewPostgresOAuthStateRepository(db)
	ctx := context.Background()

	tests := []struct {
		name      string
		saveState *auth.OAuthState
		findToken string
		wantErr   bool
		errMsg    string
	}{
		{
			name: "正常系：有効なトークンが見つかる",
			saveState: &auth.OAuthState{
				Token:     "valid-token",
				UserID:    "user-123",
				ExpiresAt: time.Now().Add(10 * time.Minute),
			},
			findToken: "valid-token",
			wantErr:   false,
		},
		{
			name:      "異常系：存在しないトークン",
			saveState: nil,
			findToken: "non-existent-token",
			wantErr:   true,
			errMsg:    "state token not found",
		},
		{
			name: "異常系：期限切れトークン",
			saveState: &auth.OAuthState{
				Token:     "expired-token",
				UserID:    "user-456",
				ExpiresAt: time.Now().Add(-1 * time.Minute), // 過去の時刻
			},
			findToken: "expired-token",
			wantErr:   true,
			errMsg:    "state token expired",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// セットアップ
			if tt.saveState != nil {
				if err := repo.Save(ctx, tt.saveState); err != nil {
					t.Fatalf("Setup failed: %v", err)
				}
			}

			// テスト実行
			result, err := repo.FindByToken(ctx, tt.findToken)

			if tt.wantErr {
				if err == nil {
					t.Error("FindByToken() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("FindByToken() error = %v", err)
			}

			if result.Token != tt.saveState.Token {
				t.Errorf("Token = %v, want %v", result.Token, tt.saveState.Token)
			}
			if result.UserID != tt.saveState.UserID {
				t.Errorf("UserID = %v, want %v", result.UserID, tt.saveState.UserID)
			}
		})
	}
}

func TestPostgresOAuthStateRepository_DeleteByToken(t *testing.T) {
	db := setupOAuthStateTestDB(t)
	repo := NewPostgresOAuthStateRepository(db)
	ctx := context.Background()

	// テストデータを保存
	state := &auth.OAuthState{
		Token:     "delete-test-token",
		UserID:    "user-789",
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := repo.Save(ctx, state); err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// 削除実行
	err := repo.DeleteByToken(ctx, state.Token)
	if err != nil {
		t.Fatalf("DeleteByToken() error = %v", err)
	}

	// 削除されたことを確認
	_, err = repo.FindByToken(ctx, state.Token)
	if err == nil {
		t.Error("Token should be deleted but was found")
	}
}

func TestPostgresOAuthStateRepository_SaveWithEmptyUserID(t *testing.T) {
	db := setupOAuthStateTestDB(t)
	repo := NewPostgresOAuthStateRepository(db)
	ctx := context.Background()

	// UserIDが空の場合（新規OAuthログイン）
	state := &auth.OAuthState{
		Token:     "no-userid-token",
		UserID:    "",
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}

	err := repo.Save(ctx, state)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	result, err := repo.FindByToken(ctx, state.Token)
	if err != nil {
		t.Fatalf("FindByToken() error = %v", err)
	}

	if result.UserID != "" {
		t.Errorf("UserID = %v, want empty string", result.UserID)
	}
}
