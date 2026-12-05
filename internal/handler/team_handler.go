package handler

import (
	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type TeamHandler struct {
	teamSvc *service.TeamService
}

func NewTeamHandler(teamSvc *service.TeamService) *TeamHandler {
	return &TeamHandler{teamSvc: teamSvc}
}

func (h *TeamHandler) ListMembers(c *gin.Context) {
	members, err := h.teamSvc.ListTeamMembers(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"items": members})
}
