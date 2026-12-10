-- 云上画团队协作与财务管理 PostgreSQL 初始化脚本
-- 说明：Golang 服务启动时也会通过 GORM AutoMigrate 自动补齐表结构与索引。

CREATE TABLE IF NOT EXISTS admins (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    status SMALLINT NOT NULL DEFAULT 1,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS teams (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id),
    phone VARCHAR(20) NOT NULL,
    name VARCHAR(50) NOT NULL,
    title VARCHAR(60) NOT NULL DEFAULT '',
    wx_openid VARCHAR(64),
    subscribe_quota INT NOT NULL DEFAULT 0,
    role VARCHAR(20) NOT NULL DEFAULT 'member',
    status SMALLINT NOT NULL DEFAULT 1,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT idx_users_team_phone UNIQUE (team_id, phone)
);

CREATE INDEX IF NOT EXISTS idx_users_team_id ON users(team_id);
CREATE INDEX IF NOT EXISTS idx_users_wx_openid ON users(wx_openid);

CREATE TABLE IF NOT EXISTS tasks (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id),
    creator_id BIGINT NOT NULL REFERENCES users(id),
    assignee_id BIGINT REFERENCES users(id),
    task_date DATE NOT NULL,
    end_date DATE,
    content TEXT NOT NULL,
    priority SMALLINT NOT NULL DEFAULT 2,
    is_activity BOOLEAN NOT NULL DEFAULT FALSE,
    is_dispatched BOOLEAN NOT NULL DEFAULT FALSE,
    confirm_status VARCHAR(20) NOT NULL DEFAULT 'none',
    confirmed_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'todo',
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tasks_team_date_status ON tasks(team_id, task_date, status);
CREATE INDEX IF NOT EXISTS idx_tasks_end_date ON tasks(end_date);
CREATE INDEX IF NOT EXISTS idx_tasks_is_activity ON tasks(is_activity);
CREATE INDEX IF NOT EXISTS idx_tasks_assignee_confirm ON tasks(assignee_id, confirm_status);
CREATE INDEX IF NOT EXISTS idx_tasks_deleted_at ON tasks(deleted_at);

CREATE TABLE IF NOT EXISTS expenses (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id),
    creator_id BIGINT NOT NULL REFERENCES users(id),
    spender_id BIGINT NOT NULL REFERENCES users(id),
    expense_date DATE NOT NULL,
    amount_cents BIGINT NOT NULL,
    category VARCHAR(50) NOT NULL,
    remark TEXT NOT NULL,
    attachments JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_expenses_team_date ON expenses(team_id, expense_date);
CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category);
CREATE INDEX IF NOT EXISTS idx_expenses_deleted_at ON expenses(deleted_at);

CREATE TABLE IF NOT EXISTS inventory_items (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id),
    creator_id BIGINT NOT NULL REFERENCES users(id),
    updated_by_id BIGINT NOT NULL REFERENCES users(id),
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL DEFAULT '物品',
    quantity NUMERIC(12, 2) NOT NULL DEFAULT 0,
    unit VARCHAR(20) NOT NULL DEFAULT '个',
    remark TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_inventory_team_updated ON inventory_items(team_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_inventory_category ON inventory_items(category);
CREATE INDEX IF NOT EXISTS idx_inventory_deleted_at ON inventory_items(deleted_at);
