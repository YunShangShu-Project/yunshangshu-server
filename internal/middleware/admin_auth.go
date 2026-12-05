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
	ctxKeyAdminID       = "auth_admin_id"
	ctxKeyAdminUsername = "auth_admin_username"
)

// AdminAuth 校验超级管理员 Bearer JWT，确保与普通用户 Token 隔离且实时确认管理员未被停用。
func AdminAuth(jwtManager *jwt.Manager, adminRepo repository.AdminRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "ADMIN_UNAUTHORIZED",
				"message": "请先使用超级管理员账号登录",
			})
			return
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := jwtManager.ParseAdmin(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "ADMIN_UNAUTHORIZED",
				"message": "管理员登录态已失效，请重新登录",
			})
			return
		}

		admin, err := adminRepo.FindByID(c.Request.Context(), claims.AdminID)
		if err != nil || admin == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "ADMIN_UNAUTHORIZED",
				"message": "管理员账号不存在",
			})
			return
		}
		if admin.Status != model.AdminStatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    "ADMIN_DISABLED",
				"message": "该管理员账号已被停用",
			})
			return
		}

		c.Set(ctxKeyAdminID, admin.ID)
		c.Set(ctxKeyAdminUsername, admin.Username)
		c.Next()
	}
}

func CurrentAdminID(c *gin.Context) uint64 {
	return c.GetUint64(ctxKeyAdminID)
}

func CurrentAdminUsername(c *gin.Context) string {
	return c.GetString(ctxKeyAdminUsername)
}
