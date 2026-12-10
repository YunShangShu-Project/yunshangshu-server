package handler

import (
	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写团队名称与手机号")
		return
	}

	resp, err := h.authSvc.Login(c.Request.Context(), req)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	resp, err := h.authSvc.GetProfile(c.Request.Context(), middleware.CurrentUserID(c))
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *AuthHandler) AddSubscribeQuota(c *gin.Context) {
	var req service.AddSubscribeQuotaRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			BadRequest(c, "订阅额度参数格式不正确")
			return
		}
	}

	resp, err := h.authSvc.AddSubscribeQuota(c.Request.Context(), middleware.CurrentUserID(c), req)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}
