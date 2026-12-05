package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
)

type TeamMemberDTO struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
	Title     string `json:"title"`
	Role      string `json:"role"`
	IsMe      bool   `json:"is_me"`
}

type CreateTeamRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateTeamRequest struct {
	Name string `json:"name" binding:"required"`
}

type AdminCreateUserRequest struct {
	TeamID uint64 `json:"team_id" binding:"required"`
	Phone  string `json:"phone" binding:"required"`
	Name   string `json:"name" binding:"required"`
	Title  string `json:"title"`
	Role   string `json:"role"`
}

type AdminUpdateUserRequest struct {
	TeamID uint64 `json:"team_id" binding:"required"`
	Phone  string `json:"phone" binding:"required"`
	Name   string `json:"name" binding:"required"`
	Title  string `json:"title"`
	Role   string `json:"role"`
}

type TeamService struct {
	teamRepo repository.TeamRepository
	userRepo repository.UserRepository
}

func NewTeamService(teamRepo repository.TeamRepository, userRepo repository.UserRepository) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
	}
}

// ListTeamMembers 获取当前团队所有启用成员（用于派遣选择、筛选等）。
func (s *TeamService) ListTeamMembers(ctx context.Context, teamID, currentUserID uint64) ([]TeamMemberDTO, error) {
	users, err := s.userRepo.ListActiveByTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}

	result := make([]TeamMemberDTO, 0, len(users))
	for i := range users {
		u := &users[i]
		result = append(result, TeamMemberDTO{
			ID:        u.ID,
			Name:      u.Name,
			ShortName: u.ShortName(),
			Title:     u.Title,
			Role:      u.Role,
			IsMe:      u.ID == currentUserID,
		})
	}
	return result, nil
}

// ================= Web 管理后台操作 =================

func (s *TeamService) AdminListTeams(ctx context.Context) ([]repository.TeamWithStats, error) {
	return s.teamRepo.ListWithStats(ctx)
}

func (s *TeamService) AdminCreateTeam(ctx context.Context, req CreateTeamRequest) (*model.Team, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "团队名称不能为空且不超过 100 字")
	}

	if _, err := s.teamRepo.FindByName(ctx, name); err == nil {
		return nil, NewAppError(http.StatusConflict, "TEAM_EXISTS", "同名团队已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	team := &model.Team{Name: name}
	if err := s.teamRepo.Create(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

func (s *TeamService) AdminUpdateTeam(ctx context.Context, teamID uint64, req UpdateTeamRequest) (*model.Team, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "团队名称不能为空且不超过 100 字")
	}

	team, err := s.teamRepo.FindByID(ctx, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if existing, err := s.teamRepo.FindByName(ctx, name); err == nil && existing.ID != team.ID {
		return nil, NewAppError(http.StatusConflict, "TEAM_EXISTS", "同名团队已存在")
	}

	team.Name = name
	if err := s.teamRepo.Update(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

func (s *TeamService) AdminListUsers(ctx context.Context, teamID *uint64) ([]model.User, error) {
	return s.userRepo.ListAll(ctx, teamID)
}

func (s *TeamService) AdminCreateUser(ctx context.Context, req AdminCreateUserRequest) (*model.User, error) {
	phone := strings.TrimSpace(req.Phone)
	name := strings.TrimSpace(req.Name)
	if !phoneRegex.MatchString(phone) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请输入正确的 11 位手机号")
	}
	if name == "" || len([]rune(name)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "成员姓名不能为空且不超过 50 字")
	}

	if _, err := s.teamRepo.FindByID(ctx, req.TeamID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NewAppError(http.StatusNotFound, "TEAM_NOT_FOUND", "所属团队不存在")
		}
		return nil, err
	}

	if _, err := s.userRepo.FindByTeamAndPhone(ctx, req.TeamID, phone); err == nil {
		return nil, NewAppError(http.StatusConflict, "USER_EXISTS", "该团队中已存在相同手机号成员")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	role := normalizeRole(req.Role)
	user := &model.User{
		TeamID: req.TeamID,
		Phone:  phone,
		Name:   name,
		Title:  strings.TrimSpace(req.Title),
		Role:   role,
		Status: model.UserStatusActive,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return s.userRepo.FindByIDWithTeam(ctx, user.ID)
}

func (s *TeamService) AdminUpdateUser(ctx context.Context, userID uint64, req AdminUpdateUserRequest) (*model.User, error) {
	phone := strings.TrimSpace(req.Phone)
	name := strings.TrimSpace(req.Name)
	if !phoneRegex.MatchString(phone) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请输入正确的 11 位手机号")
	}
	if name == "" || len([]rune(name)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "成员姓名不能为空且不超过 50 字")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if _, err := s.teamRepo.FindByID(ctx, req.TeamID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NewAppError(http.StatusNotFound, "TEAM_NOT_FOUND", "所属团队不存在")
		}
		return nil, err
	}

	if existing, err := s.userRepo.FindByTeamAndPhone(ctx, req.TeamID, phone); err == nil && existing.ID != user.ID {
		return nil, NewAppError(http.StatusConflict, "USER_EXISTS", "目标团队中已存在相同手机号成员")
	}

	user.TeamID = req.TeamID
	user.Phone = phone
	user.Name = name
	user.Title = strings.TrimSpace(req.Title)
	user.Role = normalizeRole(req.Role)
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return s.userRepo.FindByIDWithTeam(ctx, user.ID)
}

func (s *TeamService) AdminUpdateUserStatus(ctx context.Context, userID uint64, status int16) error {
	if status != model.UserStatusDisabled && status != model.UserStatusActive {
		return NewAppError(http.StatusBadRequest, "INVALID_PARAM", "状态值仅支持 0（禁用）或 1（启用）")
	}
	if _, err := s.userRepo.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.userRepo.UpdateStatus(ctx, userID, status)
}

func normalizeRole(role string) string {
	if strings.EqualFold(strings.TrimSpace(role), model.UserRoleAdmin) {
		return model.UserRoleAdmin
	}
	return model.UserRoleMember
}
