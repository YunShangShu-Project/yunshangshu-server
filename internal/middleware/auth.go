package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
	"yunshanghua/pkg/jwt"
)

const (
	ctxKeyUserID = "auth_user_id"
	ctxKeyTeamID = "auth_team_id"
	ctxKeyRole   = "auth_role"
)

// Auth 校验小程序用户的 Bearer JWT，并实时确认账号处于启用状态，同时提取不可伪造的 team_id。
func Auth(jwtManager *jwt.Manager, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "缺少认证凭证，请先登录",
			})
			return
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := jwtManager.Parse(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "登录态已失效，请重新登录",
			})
			return
		}

		user, err := userRepo.FindByID(c.Request.Context(), claims.UserID)
		if err != nil || user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "账号不存在，请重新登录",
			})
			return
		}
		if user.Status != model.UserStatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    "USER_DISABLED",
				"message": "当前账号已被停用，请联系管理员",
			})
			return
		}

		// 以数据库最新的 team_id 与 role 为准，防止后台调整团队后旧 Token 越权
		c.Set(ctxKeyUserID, user.ID)
		c.Set(ctxKeyTeamID, user.TeamID)
		c.Set(ctxKeyRole, user.Role)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) uint64 {
	return c.GetUint64(ctxKeyUserID)
}

func CurrentTeamID(c *gin.Context) uint64 {
	return c.GetUint64(ctxKeyTeamID)
}

func CurrentUserRole(c *gin.Context) string {
	return c.GetString(ctxKeyRole)
}
