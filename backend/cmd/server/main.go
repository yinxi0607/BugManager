package main

import (
	"log"
	"os"

	"bugmanager/internal/api"
	"bugmanager/internal/config"
	"bugmanager/internal/database"
	"bugmanager/internal/repository"
	"bugmanager/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET 未配置,请通过环境变量设置")
	}

	if !cfg.IsDev() {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := os.MkdirAll(cfg.UploadPath, 0o755); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("%v", err)
	}

	userRepo := &repository.UserRepo{DB: db}
	projectRepo := &repository.ProjectRepo{DB: db}
	bugRepo := &repository.BugRepo{DB: db}
	commentRepo := &repository.CommentRepo{DB: db}
	attachRepo := &repository.AttachmentRepo{DB: db}
	histRepo := &repository.HistoryRepo{DB: db}
	notifRepo := &repository.NotificationRepo{DB: db}
	apiKeyRepo := &repository.ApiKeyRepo{DB: db}

	userSvc := service.NewUserService(cfg, userRepo)
	projectSvc := service.NewProjectService(projectRepo, userRepo)
	bugSvc := service.NewBugService(bugRepo, projectRepo, userRepo, histRepo, notifRepo, attachRepo, cfg.UploadPath)
	collabSvc := service.NewCollabService(cfg, bugRepo, commentRepo, attachRepo, histRepo, notifRepo)
	apiKeySvc := service.NewApiKeyService(apiKeyRepo)

	userSvc.InitAdmin()

	handler := api.NewHandler(userSvc, projectSvc, bugSvc, collabSvc, apiKeySvc)

	r := gin.New()
	r.Use(gin.Recovery())

	api.RegisterRoutes(r, cfg, handler, db)

	addr := ":" + cfg.AppPort
	log.Printf("BugManager 服务启动: http://0.0.0.0%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
