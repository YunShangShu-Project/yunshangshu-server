package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"yunshanghua/internal/config"
	"yunshanghua/internal/database"
	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
)

func main() {
	usernameFlag := flag.String("username", "", "超级管理员登录账号（必填）")
	passwordFlag := flag.String("password", "", "超级管理员登录密码（必填，至少 6 位）")
	resetFlag := flag.Bool("reset", false, "若账号已存在，是否重置其密码并重新启用")
	flag.Parse()

	username := strings.TrimSpace(*usernameFlag)
	password := *passwordFlag
	if username == "" {
		log.Fatal("错误：请通过 -username 指定超级管理员账号，例如: create-admin -username admin -password YourPassword123")
	}
	if len(password) < 6 {
		log.Fatal("错误：密码长度至少 6 位，请通过 -password 指定")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	db, err := database.NewPostgres(cfg.Postgres, false)
	if err != nil {
		log.Fatalf("连接 PostgreSQL 失败: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("自动迁移表结构失败: %v", err)
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("密码加密失败: %v", err)
	}

	ctx := context.Background()
	adminRepo := repository.NewAdminRepository(db)

	existing, err := adminRepo.FindByUsername(ctx, username)
	if err == nil {
		if !*resetFlag {
			log.Fatalf("超级管理员账号 %q 已存在；如需重置密码请追加 -reset 参数", username)
		}
		existing.PasswordHash = string(hashBytes)
		existing.Status = model.AdminStatusActive
		if err := adminRepo.Update(ctx, existing); err != nil {
			log.Fatalf("重置超级管理员密码失败: %v", err)
		}
		fmt.Printf("成功重置超级管理员账号: id=%d, username=%s\n", existing.ID, existing.Username)
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Fatalf("查询管理员失败: %v", err)
	}

	admin := &model.Admin{
		Username:     username,
		PasswordHash: string(hashBytes),
		Status:       model.AdminStatusActive,
	}
	if err := adminRepo.Create(ctx, admin); err != nil {
		log.Fatalf("创建超级管理员失败: %v", err)
	}

	fmt.Printf("成功创建超级管理员账号: id=%d, username=%s\n", admin.ID, admin.Username)
}
