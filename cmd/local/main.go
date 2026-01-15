package main

import (
	"context"
	"log"

	"tofunote-backend/infra"
	"tofunote-backend/infra/oauth"
	"tofunote-backend/routes"
	"tofunote-backend/routes/middleware"

	"tofunote-backend/api/controllers"
	"tofunote-backend/repositories"
	"tofunote-backend/usecases"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	infra.Initialize()
	dbConn := infra.SetupDB()
	middleware.SetAuthDB(dbConn)

	// Existing repositories and use cases
	diaryRepository := repositories.NewDiaryRepository(dbConn)
	diaryUsecase := usecases.NewDiaryUsecase(diaryRepository)
	diaryController := controllers.NewDiaryController(diaryUsecase)

	diaryAnalysisUsecase := usecases.NewDiaryAnalysisUsecase(diaryRepository)
	diaryAnalysisController := controllers.NewDiaryAnalysisController(diaryAnalysisUsecase)

	userRepo := repositories.NewUserRepository(dbConn)
	withdrawUsecase := usecases.NewUserWithdrawUsecase(userRepo, diaryRepository)
	userController := controllers.NewUserController(userRepo, withdrawUsecase)

	// NEW: OAuth setup
	oauthStateRepo := repositories.NewPostgresOAuthStateRepository(dbConn)

	providerFactory, err := oauth.NewProviderFactory(ctx)
	if err != nil {
		log.Fatalf("OAuth Provider Factory初期化失敗: %v", err)
	}

	oauthLoginUsecase := usecases.NewOAuthLoginUsecase(userRepo, oauthStateRepo, providerFactory)
	oauthLinkUsecase := usecases.NewOAuthLinkUsecase(userRepo, oauthStateRepo, providerFactory)
	oauthController := controllers.NewOAuthController(oauthLoginUsecase, oauthLinkUsecase)

	router := gin.Default()

	// CORS設定を追加
	routes.SetupCORS(router)

	// SwaggerUIとOpenAPI仕様書のエンドポイントを設定
	routes.SetupSwaggerEndpoints(router)

	// APIエンドポイントを設定
	routes.SetupAPIEndpoints(router, diaryController, diaryAnalysisController, userController, oauthController)

	router.Run()
}
