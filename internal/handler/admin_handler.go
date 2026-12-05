package handler

import (
	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type AdminHandler struct {
	adminAuthSvc *service.AdminAuthService
	teamSvc      *service.TeamService
}

func NewAdminHandler(adminAuthSvc *service.AdminAuthService, teamSvc *service.TeamService) *AdminHandler {
	return &AdminHandler{
		adminAuthSvc: adminAuthSvc,
		teamSvc:      teamSvc,
	}
}

func (h *AdminHandler) Login(c *gin.Context) {
	var req service.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请输入超级管理员账号和密码")
		return
	}
	resp, err := h.adminAuthSvc.Login(c.Request.Context(), req)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *AdminHandler) Me(c *gin.Context) {
	resp, err := h.adminAuthSvc.GetProfile(c.Request.Context(), middleware.CurrentAdminID(c))
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *AdminHandler) ListTeams(c *gin.Context) {
	teams, err := h.teamSvc.AdminListTeams(c.Request.Context())
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"items": teams})
}

func (h *AdminHandler) CreateTeam(c *gin.Context) {
	var req service.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供团队名称")
		return
	}
	team, err := h.teamSvc.AdminCreateTeam(c.Request.Context(), req)
	if err != nil {
		HandleError(c, err)
		return
	}
	Created(c, team)
}

func (h *AdminHandler) UpdateTeam(c *gin.Context) {
	teamID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req service.UpdateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供团队名称")
		return
	}
	team, err := h.teamSvc.AdminUpdateTeam(c.Request.Context(), teamID, req)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, team)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	teamID, ok := parseOptionalUintQuery(c, "team_id")
	if !ok {
		return
	}
	users, err := h.teamSvc.AdminListUsers(c.Request.Context(), teamID)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"items": users})
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req service.AdminCreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供所属团队 ID、手机号与成员姓名")
		return
	}
	user, err := h.teamSvc.AdminCreateUser(c.Request.Context(), req)
	if err != nil {
		HandleError(c, err)
		return
	}
	Created(c, user)
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	userID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req service.AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供所属团队 ID、手机号与成员姓名")
		return
	}
	user, err := h.teamSvc.AdminUpdateUser(c.Request.Context(), userID, req)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, user)
}

type updateUserStatusRequest struct {
	Status int16 `json:"status"`
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	userID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req updateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供有效的状态值 0 或 1")
		return
	}
	if err := h.teamSvc.AdminUpdateUserStatus(c.Request.Context(), userID, req.Status); err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"id": userID, "status": req.Status})
}
