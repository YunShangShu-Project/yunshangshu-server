# 云上书团队协作与财务管理 — Golang 后端服务

基于 **Go + Gin + GORM + PostgreSQL** 构建的微信小程序后端服务，采用清晰的分层模块化结构，支持多团队数据隔离、周一起始事务日历、事务派遣与微信订阅通知、团队财务消费管理，以及供 Web 管理后台调用的团队/白名单管理接口。

## 目录结构

```text
.
├── cmd/
│   ├── server/main.go               # 服务入口与优雅停机
│   └── create-admin/main.go         # 服务端创建/重置超级管理员账号脚本
├── internal/
│   ├── config/                      # 环境变量配置加载
│   ├── database/                    # PostgreSQL 连接池与 AutoMigrate
│   ├── model/                       # 数据模型（Team / User / Task / Expense）
│   ├── repository/                  # 数据访问层（接口化，便于扩展与单测）
│   ├── service/                     # 核心业务逻辑与微信订阅消息封装
│   ├── middleware/                  # JWT 鉴权、Admin Key 鉴权、CORS、登录限流
│   ├── handler/                     # HTTP 控制器与统一 JSON 响应
│   └── router/                      # 路由注册
├── pkg/jwt/                         # JWT 签发与解析封装
├── migrations/001_init.sql          # PostgreSQL 初始化建表 SQL
├── .github/workflows/docker-publish.yml  # 推送 Git Tag 自动构建推送 Docker Hub
├── Dockerfile                       # 多阶段构建极简运行镜像
└── docker-compose.yml               # PostgreSQL + API 一键部署编排
```

## API 接口一览

### 1. 健康检查
- `GET /healthz`

### 2. 小程序认证与成员
- `POST /api/v1/auth/login` — 团队名称 + 手机号白名单登录（支持附带 `wx.login` 的 `login_code` 静默绑定 `openid`）
- `GET /api/v1/auth/me` — 获取当前成员、所属团队与待确认派遣数量（需 `Authorization: Bearer <token>`）
- `GET /api/v1/team/members` — 获取同团队启用成员列表

### 3. 工作事务与任务大堂模块（需 Bearer Token）
- `GET /api/v1/tasks/year?year=2026&status=todo` — 按年 1~12 月列表（仅返回当前成员自己的任务 + 全员可见的活动日）
- `GET /api/v1/tasks/calendar?month=2026-12&status=todo&limit=4` — 周一起始月日历数据（含每日预览与 `+N` 溢出数）
- `GET /api/v1/tasks/day?date=2026-12-05&status=all&member_id=` — 当天全员事务详情与统计
- `GET /api/v1/tasks/hall?scope=todo&date=` — 任务大堂：支持 `todo`（未完成，未指定排最前）、`unassigned`（仅未指定）、`done`（已完成）、`mine`（仅当前成员自己的未完成任务）
- `POST /api/v1/tasks` — 新增团队共享事务
- `POST /api/v1/tasks/activity` — 发布全员可见的「活动日」（支持日期区间与重要程度）
- `POST /api/v1/tasks/dispatch` — 发布任务：支持指定成员（异步发送微信订阅消息）或不指定成员（`assignee_id` 为空/0，进入任务大堂）
- `POST /api/v1/tasks/:id/claim` — 抢任务（原子操作，成功后该任务自动隶属于当前成员）
- `PATCH /api/v1/tasks/:id/confirm` — 被派遣成员点击「收到」，标记为 `confirmed`
- `PATCH /api/v1/tasks/:id/status` — 切换完成状态（`todo` / `done`）
- `PUT /api/v1/tasks/:id` — 编辑事务
- `DELETE /api/v1/tasks/:id` — 删除事务

### 4. 财务消费与凭证上传（需 Bearer Token）
- `GET /api/v1/expenses?month=2026-12&category=&spender_id=` — 月度消费汇总、分类占比与按日分组明细
- `GET /api/v1/expenses/:id` — 消费详情
- `POST /api/v1/expenses` — 新增消费记录（支持 `amount_cents` 分或 `amount_yuan` 元）
- `PUT /api/v1/expenses/:id` — 编辑消费记录
- `DELETE /api/v1/expenses/:id` — 删除消费记录
- `POST /api/v1/upload/image` — 上传凭证图片（字段名 `file`，仅允许 JPG/PNG/WebP）

### 5. 团队库存管理（需 Bearer Token）
- `GET /api/v1/inventory?category=&keyword=` — 库存列表（支持按分类与关键词搜索）
- `POST /api/v1/inventory` — 新增任意库存记录（食材、物品、耗材等）
- `PUT /api/v1/inventory/:id` — 编辑名称、分类、数量、单位与备注
- `PATCH /api/v1/inventory/:id/quantity` — 快捷更新库存数量（支持直接设值 `quantity` 或步进 `delta`）
- `DELETE /api/v1/inventory/:id` — 删除库存记录

### 5. 超级管理员接口（小程序登录页顶部 Logo 连点 5 次进入，Bearer Admin JWT 鉴权）
- `POST /api/v1/admin/login` — 超级管理员账号密码登录
- `GET /api/v1/admin/me` — 校验当前管理员登录态
- `GET /api/v1/admin/teams` / `POST /api/v1/admin/teams` / `PUT /api/v1/admin/teams/:id`
- `GET /api/v1/admin/users?team_id=` / `POST /api/v1/admin/users` / `PUT /api/v1/admin/users/:id` / `PATCH /api/v1/admin/users/:id/status`

## 服务端添加超级管理员账号

超级管理员账号不开放注册，需在服务端执行脚本创建（密码自动使用 bcrypt 加密）：

- **Docker Compose 环境**：
  ```bash
  docker compose exec api /app/create-admin -username admin -password 'YourStrongPassword123'
  ```
- **本地 Go 环境**：
  ```bash
  go run ./cmd/create-admin -username admin -password 'YourStrongPassword123'
  ```
- 如需重置已有管理员密码，追加 `-reset` 参数即可。

## Docker Compose 部署

1. 复制环境变量配置并修改密码与密钥：
   ```bash
   cp .env.example .env
   ```
2. 本地构建并启动 PostgreSQL 与 API 服务：
   ```bash
   docker compose up -d --build
   ```
3. 如果使用 Docker Hub 上已构建的镜像部署：
   ```bash
   docker compose pull && docker compose up -d
   ```

## GitHub Actions 自动推送镜像到 Docker Hub

工作流文件位于 `.github/workflows/docker-publish.yml`，**仅在推送新的 Git Tag 时触发**，自动构建 `linux/amd64` + `linux/arm64` 多架构镜像并推送到 Docker Hub。

在 GitHub 仓库的 **Settings -> Secrets and variables -> Actions** 中配置：
- **Secrets**:
  - `DOCKERHUB_USERNAME`：Docker Hub 用户名
  - `DOCKERHUB_TOKEN`：Docker Hub Access Token（推荐使用 Read & Write 权限 Token）
- **Variables（可选）**:
  - `DOCKERHUB_IMAGE_NAME`：镜像仓库名（默认 `yunshanghua-api`）

发版命令示例：
```bash
git tag v1.0.0
git push origin v1.0.0
```
