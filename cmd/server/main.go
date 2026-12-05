package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yunshanghua/internal/config"
	"yunshanghua/internal/database"
	"yunshanghua/internal/handler"
	"yunshanghua/internal/repository"
	"yunshanghua/internal/router"
	"yunshanghua/internal/service"
	"yunshanghua/pkg/jwt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	if err := os.MkdirAll(cfg.Upload.Dir, 0o755); err != nil {
		log.Fatalf("create upload dir failed: %v", err)
	}

	db, err := database.NewPostgres(cfg.Postgres, cfg.Server.GinMode == "debug")
	if err != nil {
		log.Fatalf("init postgres failed: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 依赖组装：Repository -> Service -> Handler
	adminRepo := repository.NewAdminRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	expenseRepo := repository.NewExpenseRepository(db)
	inventoryRepo := repository.NewInventoryRepository(db)

	jwtManager := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.TTL, cfg.Admin.JWTSecret, cfg.Admin.JWTTTL)
	wxClient := service.NewWeChatClient(cfg.WeChat)

	authSvc := service.NewAuthService(teamRepo, userRepo, taskRepo, jwtManager, wxClient)
	adminAuthSvc := service.NewAdminAuthService(adminRepo, jwtManager)
	teamSvc := service.NewTeamService(teamRepo, userRepo)
	taskSvc := service.NewTaskService(taskRepo, userRepo, wxClient, cfg.Server.Location)
	expenseSvc := service.NewExpenseService(expenseRepo, userRepo, cfg.Server.Location)
	inventorySvc := service.NewInventoryService(inventoryRepo, cfg.Server.Location)

	engine := router.Setup(cfg, jwtManager, userRepo, adminRepo, router.Handlers{
		Health:    handler.NewHealthHandler(db),
		Auth:      handler.NewAuthHandler(authSvc),
		Team:      handler.NewTeamHandler(teamSvc),
		Task:      handler.NewTaskHandler(taskSvc),
		Expense:   handler.NewExpenseHandler(expenseSvc),
		Inventory: handler.NewInventoryHandler(inventorySvc),
		Upload:    handler.NewUploadHandler(cfg.Upload),
		Admin:     handler.NewAdminHandler(adminAuthSvc, teamSvc),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("yunshanghua API server listening on :%s (mode=%s, tz=%s)",
			cfg.Server.Port, cfg.Server.GinMode, cfg.Server.Timezone)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// 监听系统信号，执行优雅停机
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("server stopped")
}
