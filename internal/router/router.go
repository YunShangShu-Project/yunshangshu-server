package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"yunshanghua/internal/config"
	"yunshanghua/internal/handler"
	"yunshanghua/internal/middleware"
	"yunshanghua/internal/repository"
	"yunshanghua/pkg/jwt"
)

type Handlers struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Team      *handler.TeamHandler
	Task      *handler.TaskHandler
	Expense   *handler.ExpenseHandler
	Inventory *handler.InventoryHandler
	Upload    *handler.UploadHandler
	Admin     *handler.AdminHandler
}

func Setup(
	cfg *config.Config,
	jwtManager *jwt.Manager,
	userRepo repository.UserRepository,
	adminRepo repository.AdminRepository,
	h Handlers,
) *gin.Engine {
	gin.SetMode(cfg.Server.GinMode)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS())

	// 静态文件访问（消费凭证图片）
	r.Static(cfg.Upload.PublicPrefix, cfg.Upload.Dir)

	// 健康检查（Docker Compose / 负载均衡探针）
	r.GET("/healthz", h.Health.Check)

	v1 := r.Group("/api/v1")
	{
		// 小程序登录（团队名 + 手机号，附带 IP 限流防暴力枚举）
		v1.POST("/auth/login", middleware.RateLimit(30, time.Minute), h.Auth.Login)

		// 小程序已登录业务接口（强校验 JWT + 实时账号状态 + team_id 多租户隔离）
		authed := v1.Group("")
		authed.Use(middleware.Auth(jwtManager, userRepo))
		{
			authed.GET("/auth/me", h.Auth.Me)
			authed.POST("/auth/subscribe-quota", h.Auth.AddSubscribeQuota)
			authed.GET("/team/members", h.Team.ListMembers)

			// 工作事务与任务大堂模块
			tasks := authed.Group("/tasks")
			{
				tasks.GET("/year", h.Task.GetYear)
				tasks.GET("/calendar", h.Task.GetCalendar)
				tasks.GET("/day", h.Task.GetDayTasks)
				tasks.GET("/hall", h.Task.ListHall)
				tasks.POST("", h.Task.Create)
				tasks.POST("/activity", h.Task.CreateActivity)
				tasks.POST("/dispatch", h.Task.Dispatch)
				tasks.POST("/:id/claim", h.Task.Claim)
				tasks.PATCH("/:id/confirm", h.Task.Confirm)
				tasks.PATCH("/:id/status", h.Task.UpdateStatus)
				tasks.PUT("/:id", h.Task.Update)
				tasks.DELETE("/:id", h.Task.Delete)
			}

			// 财务消费模块
			expenses := authed.Group("/expenses")
			{
				expenses.GET("", h.Expense.ListMonthly)
				expenses.GET("/:id", h.Expense.Detail)
				expenses.POST("", h.Expense.Create)
				expenses.PUT("/:id", h.Expense.Update)
				expenses.DELETE("/:id", h.Expense.Delete)
			}

			// 团队库存模块
			inventory := authed.Group("/inventory")
			{
				inventory.GET("", h.Inventory.List)
				inventory.POST("", h.Inventory.Create)
				inventory.PUT("/:id", h.Inventory.Update)
				inventory.PATCH("/:id/quantity", h.Inventory.UpdateQuantity)
				inventory.DELETE("/:id", h.Inventory.Delete)
			}

			// 凭证上传模块
			authed.POST("/upload/image", h.Upload.UploadImage)
		}

		// 超级管理员登录（小程序隐藏入口账号密码登录，附带限流）
		v1.POST("/admin/login", middleware.RateLimit(20, time.Minute), h.Admin.Login)

		// 超级管理员管理接口（Bearer Admin JWT 鉴权：团队管理与用户管理）
		admin := v1.Group("/admin")
		admin.Use(middleware.AdminAuth(jwtManager, adminRepo))
		{
			admin.GET("/me", h.Admin.Me)

			admin.GET("/teams", h.Admin.ListTeams)
			admin.POST("/teams", h.Admin.CreateTeam)
			admin.PUT("/teams/:id", h.Admin.UpdateTeam)

			admin.GET("/users", h.Admin.ListUsers)
			admin.POST("/users", h.Admin.CreateUser)
			admin.PUT("/users/:id", h.Admin.UpdateUser)
			admin.PATCH("/users/:id/status", h.Admin.UpdateUserStatus)
		}
	}

	return r
}
