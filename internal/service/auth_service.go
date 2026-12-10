package service

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
	"yunshanghua/pkg/jwt"
)

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

type LoginRequest struct {
	TeamName  string `json:"team_name" binding:"required"`
	Phone     string `json:"phone" binding:"required"`
	LoginCode string `json:"login_code"`
}

type UserProfileDTO struct {
	ID             uint64 `json:"id"`
	TeamID         uint64 `json:"team_id"`
	Name           string `json:"name"`
	ShortName      string `json:"short_name"`
	Phone          string `json:"phone"`
	Title          string `json:"title"`
	Role           string `json:"role"`
	SubscribeQuota int    `json:"subscribe_quota"`
	WxBound        bool   `json:"wx_bound"`
}

type AddSubscribeQuotaRequest struct {
	Delta     int    `json:"delta"`
	LoginCode string `json:"login_code"`
}

type SubscribeQuotaResponse struct {
	SubscribeQuota int  `json:"subscribe_quota"`
	WxBound        bool `json:"wx_bound"`
}

type TeamDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type LoginResponse struct {
	Token     string         `json:"token"`
	ExpiresIn int64          `json:"expires_in"`
	User      UserProfileDTO `json:"user"`
	Team      TeamDTO        `json:"team"`
}

type MeResponse struct {
	User                UserProfileDTO `json:"user"`
	Team                TeamDTO        `json:"team"`
	PendingConfirmCount int64          `json:"pending_confirm_count"`
}

type AuthService struct {
	teamRepo   repository.TeamRepository
	userRepo   repository.UserRepository
	taskRepo   repository.TaskRepository
	jwtManager *jwt.Manager
	wxClient   WeChatClient
}

func NewAuthService(
	teamRepo repository.TeamRepository,
	userRepo repository.UserRepository,
	taskRepo repository.TaskRepository,
	jwtManager *jwt.Manager,
	wxClient WeChatClient,
) *AuthService {
	return &AuthService{
		teamRepo:   teamRepo,
		userRepo:   userRepo,
		taskRepo:   taskRepo,
		jwtManager: jwtManager,
		wxClient:   wxClient,
	}
}

// Login 使用「团队名称 + 用户填写手机号」联合校验白名单，并在传入 wx.login code 时静默绑定 openid。
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	teamName := strings.TrimSpace(req.TeamName)
	phone := strings.TrimSpace(req.Phone)

	if teamName == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请输入团队名称")
	}
	if !phoneRegex.MatchString(phone) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请输入正确的 11 位手机号")
	}

	team, err := s.teamRepo.FindByName(ctx, teamName)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAuthNotMatched
		}
		return nil, err
	}

	user, err := s.userRepo.FindByTeamAndPhone(ctx, team.ID, phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAuthNotMatched
		}
		return nil, err
	}

	if user.Status != model.UserStatusActive {
		return nil, ErrUserDisabled
	}

	var openIDPtr *string
	if code := strings.TrimSpace(req.LoginCode); code != "" && s.wxClient != nil && s.wxClient.IsConfigured() {
		openID, wxErr := s.wxClient.Code2Session(ctx, code)
		if wxErr != nil {
			// 微信 openid 绑定失败不阻塞正常登录，记录日志便于排查
			log.Printf("[auth] bind wx openid failed for user=%d: %v", user.ID, wxErr)
		} else if openID != "" {
			openIDPtr = &openID
		}
	}

	if err := s.userRepo.UpdateLoginInfo(ctx, user.ID, openIDPtr, time.Now()); err != nil {
		log.Printf("[auth] update login info failed for user=%d: %v", user.ID, err)
	} else if openIDPtr != nil {
		user.WxOpenID = openIDPtr
	}

	token, ttl, err := s.jwtManager.Generate(user.ID, team.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:     token,
		ExpiresIn: int64(ttl.Seconds()),
		User:      toUserProfileDTO(user),
		Team: TeamDTO{
			ID:   team.ID,
			Name: team.Name,
		},
	}, nil
}

// GetProfile 返回当前登录成员、所属团队与待确认派遣事务数量（供首页展示）。
func (s *AuthService) GetProfile(ctx context.Context, userID uint64) (*MeResponse, error) {
	user, err := s.userRepo.FindByIDWithTeam(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	if user.Status != model.UserStatusActive {
		return nil, ErrUserDisabled
	}
	if user.Team == nil {
		return nil, ErrNotFound
	}

	pendingCount, err := s.taskRepo.CountPendingConfirm(ctx, user.TeamID, user.ID)
	if err != nil {
		return nil, err
	}

	return &MeResponse{
		User: toUserProfileDTO(user),
		Team: TeamDTO{
			ID:   user.Team.ID,
			Name: user.Team.Name,
		},
		PendingConfirmCount: pendingCount,
	}, nil
}

// AddSubscribeQuota 用户通过微信订阅消息授权后，递增剩余提醒额度，并按需静默补绑 wx_openid。
func (s *AuthService) AddSubscribeQuota(ctx context.Context, userID uint64, req AddSubscribeQuotaRequest) (*SubscribeQuotaResponse, error) {
	delta := req.Delta
	if delta == 0 {
		delta = 1
	}
	if delta < 1 || delta > 10 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "单次增加额度需在 1~10 之间")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	if user.Status != model.UserStatusActive {
		return nil, ErrUserDisabled
	}

	wxBound := user.WxOpenID != nil && *user.WxOpenID != ""
	if code := strings.TrimSpace(req.LoginCode); code != "" && s.wxClient != nil && s.wxClient.IsConfigured() {
		openID, wxErr := s.wxClient.Code2Session(ctx, code)
		if wxErr != nil {
			log.Printf("[auth] bind wx openid on subscribe failed for user=%d: %v", user.ID, wxErr)
		} else if openID != "" {
			if err := s.userRepo.UpdateWxOpenID(ctx, user.ID, openID); err != nil {
				log.Printf("[auth] update wx openid failed for user=%d: %v", user.ID, err)
			} else {
				wxBound = true
			}
		}
	}

	newQuota, err := s.userRepo.IncrementSubscribeQuota(ctx, user.ID, delta)
	if err != nil {
		return nil, err
	}

	return &SubscribeQuotaResponse{
		SubscribeQuota: newQuota,
		WxBound:        wxBound,
	}, nil
}

func toUserProfileDTO(u *model.User) UserProfileDTO {
	return UserProfileDTO{
		ID:             u.ID,
		TeamID:         u.TeamID,
		Name:           u.Name,
		ShortName:      u.ShortName(),
		Phone:          maskPhone(u.Phone),
		Title:          u.Title,
		Role:           u.Role,
		SubscribeQuota: u.SubscribeQuota,
		WxBound:        u.WxOpenID != nil && *u.WxOpenID != "",
	}
}

func maskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}
