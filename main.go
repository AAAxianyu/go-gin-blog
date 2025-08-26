package main

import (
	"log"

	"gin-test/internal/controller"
	"gin-test/internal/database"
	"gin-test/internal/handler"
	"gin-test/internal/repo"
	"gin-test/internal/router"
	"gin-test/internal/service"

	"github.com/joho/godotenv"
)

func buildHandlers() (*handler.UserHandler, *handler.ArticleHandler, *handler.CommentHandler, *handler.AdminHandler) {
	// 本地开发自动加载 .env（生产环境可通过平台环境变量提供）
	_ = godotenv.Load()

	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	userRepo := repo.NewUserRepo(db)
	articleRepo := repo.NewArticleRepo(db)
	commentRepo := repo.NewCommentRepo(db)
	adminRepo := repo.NewAdminRepo(db)

	userSvc := service.NewUserService(userRepo)
	articleSvc := service.NewArticleService(articleRepo)
	commentSvc := service.NewCommentService(commentRepo)
	adminSvc := service.NewAdminService(adminRepo)

	userCtl := controller.NewUserController(userSvc)
	articleCtl := controller.NewArticleController(articleSvc)
	commentCtl := controller.NewCommentController(commentSvc)
	adminCtl := controller.NewAdminController(adminSvc)

	userH := handler.NewUserHandler(userCtl)
	articleH := handler.NewArticleHandler(articleCtl)
	commentH := handler.NewCommentHandler(commentCtl)
	adminH := handler.NewAdminHandler(adminCtl)

	return userH, articleH, commentH, adminH
}

func main() {
	userH, articleH, commentH, adminH := buildHandlers()
	r := router.SetupRouter(userH, articleH, commentH, adminH)
	_ = r.Run(":8080")
}
