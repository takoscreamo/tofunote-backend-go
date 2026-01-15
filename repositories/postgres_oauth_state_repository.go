package repositories

import (
	"context"
	"fmt"
	"time"

	"tofunote-backend/domain/auth"

	"gorm.io/gorm"
)

// PostgresOAuthStateRepository implements auth.StateRepository using PostgreSQL
type PostgresOAuthStateRepository struct {
	db *gorm.DB
}

// OAuthStateModel represents the oauth_states table
type OAuthStateModel struct {
	StateToken string    `gorm:"primaryKey;type:varchar(255);column:state_token"`
	UserID     string    `gorm:"type:varchar(255);column:user_id"`
	ExpiresAt  time.Time `gorm:"type:timestamp;column:expires_at;index"`
	CreatedAt  time.Time `gorm:"type:timestamp;column:created_at;autoCreateTime"`
}

func (OAuthStateModel) TableName() string {
	return "oauth_states"
}

// NewPostgresOAuthStateRepository creates a new PostgreSQL-based OAuth state repository
func NewPostgresOAuthStateRepository(db *gorm.DB) auth.StateRepository {
	return &PostgresOAuthStateRepository{db: db}
}

// Save stores an OAuth state token in PostgreSQL
func (r *PostgresOAuthStateRepository) Save(ctx context.Context, state *auth.OAuthState) error {
	model := OAuthStateModel{
		StateToken: state.Token,
		UserID:     state.UserID,
		ExpiresAt:  state.ExpiresAt,
	}

	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return fmt.Errorf("OAuth state保存失敗: %w", err)
	}

	return nil
}

// FindByToken retrieves an OAuth state token from PostgreSQL
func (r *PostgresOAuthStateRepository) FindByToken(ctx context.Context, token string) (*auth.OAuthState, error) {
	var model OAuthStateModel
	if err := r.db.WithContext(ctx).Where("state_token = ?", token).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("state token not found")
		}
		return nil, fmt.Errorf("OAuth state取得失敗: %w", err)
	}

	// Check expiration
	if time.Now().After(model.ExpiresAt) {
		return nil, fmt.Errorf("state token expired")
	}

	return &auth.OAuthState{
		Token:     model.StateToken,
		UserID:    model.UserID,
		ExpiresAt: model.ExpiresAt,
	}, nil
}

// DeleteByToken removes an OAuth state token from PostgreSQL
func (r *PostgresOAuthStateRepository) DeleteByToken(ctx context.Context, token string) error {
	if err := r.db.WithContext(ctx).Where("state_token = ?", token).Delete(&OAuthStateModel{}).Error; err != nil {
		return fmt.Errorf("OAuth state削除失敗: %w", err)
	}

	return nil
}
