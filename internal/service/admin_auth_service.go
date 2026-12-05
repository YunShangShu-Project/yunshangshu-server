package service

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
	"yunshanghua/pkg/jwt"
)

type AdminLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AdminDTO struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
}

type AdminLoginResponse struct {
	Token     string   `json:"token"`
	ExpiresIn int64    `json:"expires_in"`
	Admin     AdminDTO `json:"admin"`
}

type AdminAuthService struct {
	adminRepo  repository.AdminRepository
	jwtManager *jwt.Manager
}

func NewAdminAuthService(adminRepo repository.AdminRepository, jwtManager *jwt.Manager) *AdminAuthService {
	return &AdminAuthService{
		adminRepo:  adminRepo,
		jwtManager: jwtManager,
	}
}

func (s *AdminAuthService) Login(ctx context.Context, req AdminLoginRequest) (*AdminLoginResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请输入超级管理员账号和密码")
	}

	admin, err := s.adminRepo.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NewAppError(http.StatusUnauthorized, "ADMIN_AUTH_FAILED", "管理员账号或密码错误")
		}
		return nil, err
	}

	if admin.Status != model.AdminStatusActive {
		return nil, NewAppError(http.StatusForbidden, "ADMIN_DISABLED", "该管理员账号已被停用")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, NewAppError(http.StatusUnauthorized, "ADMIN_AUTH_FAILED", "管理员账号或密码错误")
	}

	if err := s.adminRepo.UpdateLastLogin(ctx, admin.ID, time.Now()); err != nil {
		log.Printf("[admin-auth] update last login failed for admin=%d: %v", admin.ID, err)
	}

	token, ttl, err := s.jwtManager.GenerateAdmin(admin.ID, admin.Username)
	if err != nil {
		return nil, err
	}

	return &AdminLoginResponse{
		Token:     token,
		ExpiresIn: int64(ttl.Seconds()),
		Admin: AdminDTO{
			ID:       admin.ID,
			Username: admin.Username,
		},
	}, nil
}

func (s *AdminAuthService) GetProfile(ctx context.Context, adminID uint64) (*AdminDTO, error) {
	admin, err := s.adminRepo.FindByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NewAppError(http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "管理员登录态无效")
		}
		return nil, err
	}
	if admin.Status != model.AdminStatusActive {
		return nil, NewAppError(http.StatusForbidden, "ADMIN_DISABLED", "该管理员账号已被停用")
	}
	return &AdminDTO{
		ID:       admin.ID,
		Username: admin.Username,
	}, nil
}
