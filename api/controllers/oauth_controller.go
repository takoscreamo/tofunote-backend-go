package controllers

import (
	"net/http"
	"os"

	"tofunote-backend/infra"
	"tofunote-backend/usecases"

	"github.com/gin-gonic/gin"
)

// OAuthController handles OAuth-related HTTP requests
type OAuthController struct {
	oauthLoginUsecase *usecases.OAuthLoginUsecase
	oauthLinkUsecase  *usecases.OAuthLinkUsecase
}

// NewOAuthController creates a new OAuth controller
func NewOAuthController(
	loginUsecase *usecases.OAuthLoginUsecase,
	linkUsecase *usecases.OAuthLinkUsecase,
) *OAuthController {
	return &OAuthController{
		oauthLoginUsecase: loginUsecase,
		oauthLinkUsecase:  linkUsecase,
	}
}

// GoogleLogin initiates Google OAuth flow
// GET /api/auth/google
func (c *OAuthController) GoogleLogin(ctx *gin.Context) {
	authURL, err := c.oauthLoginUsecase.InitiateOAuth(ctx.Request.Context(), "google")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "OAuth開始失敗: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// GoogleCallback handles Google OAuth callback
// GET /api/auth/google/callback?code=xxx&state=yyy
func (c *OAuthController) GoogleCallback(ctx *gin.Context) {
	code := ctx.Query("code")
	state := ctx.Query("state")

	if code == "" || state == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "codeまたはstateパラメータがありません"})
		return
	}

	user, err := c.oauthLoginUsecase.CompleteOAuth(ctx.Request.Context(), "google", code, state)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "OAuth認証失敗: " + err.Error()})
		return
	}

	// Generate JWT token
	token, err := infra.GenerateToken(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "トークン生成失敗"})
		return
	}

	// Set HttpOnly cookies for tokens
	secure := os.Getenv("ENV") == "prod" // HTTPS only in production

	ctx.SetCookie("token", token, 24*60*60, "/", "", secure, true)
	ctx.SetCookie("refresh_token", user.RefreshToken, 30*24*60*60, "/", "", secure, true)

	// Redirect to frontend
	frontendURL := os.Getenv("FRONTEND_URL")
	ctx.Redirect(http.StatusTemporaryRedirect, frontendURL+"/auth/callback")
}

// LinkGoogleAccount initiates OAuth flow for linking guest account
// POST /api/auth/link/google (requires authentication)
func (c *OAuthController) LinkGoogleAccount(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "認証が必要です"})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "無効なユーザーID"})
		return
	}

	authURL, err := c.oauthLinkUsecase.InitiateLinking(ctx.Request.Context(), userIDStr, "google")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "リンク開始失敗: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// LinkGoogleCallback handles callback for linking guest account
// GET /api/auth/link/google/callback?code=xxx&state=yyy
func (c *OAuthController) LinkGoogleCallback(ctx *gin.Context) {
	code := ctx.Query("code")
	state := ctx.Query("state")

	if code == "" || state == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "codeまたはstateパラメータがありません"})
		return
	}

	user, err := c.oauthLinkUsecase.CompleteLinking(ctx.Request.Context(), "google", code, state)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "アカウントリンク失敗: " + err.Error()})
		return
	}

	// Generate new JWT token
	token, err := infra.GenerateToken(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "トークン生成失敗"})
		return
	}

	// Set HttpOnly cookies
	secure := os.Getenv("ENV") == "prod"
	ctx.SetCookie("token", token, 24*60*60, "/", "", secure, true)
	ctx.SetCookie("refresh_token", user.RefreshToken, 30*24*60*60, "/", "", secure, true)

	// Redirect to frontend
	frontendURL := os.Getenv("FRONTEND_URL")
	ctx.Redirect(http.StatusTemporaryRedirect, frontendURL+"/auth/link/success")
}
