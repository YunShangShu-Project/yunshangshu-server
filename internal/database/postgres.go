package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"yunshanghua/internal/config"
	"yunshanghua/internal/model"
)

func NewPostgres(cfg config.PostgresConfig, isDebug bool) (*gorm.DB, error) {
	logLevel := logger.Warn
	if isDebug {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("unwrap sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}

// AutoMigrate 自动同步核心业务表结构与索引。
func AutoMigrate(db *gorm.DB) error {
	// 兼容旧库：早期 GORM 将 User.WxOpenID 自动映射为 wx_open_id，启动时自动迁移为 wx_openid
	if db.Migrator().HasTable(&model.User{}) {
		hasOld := db.Migrator().HasColumn(&model.User{}, "wx_open_id")
		hasNew := db.Migrator().HasColumn(&model.User{}, "wx_openid")
		if hasOld && !hasNew {
			if err := db.Exec("ALTER TABLE users RENAME COLUMN wx_open_id TO wx_openid").Error; err != nil {
				return fmt.Errorf("rename users.wx_open_id to wx_openid: %w", err)
			}
		} else if hasOld && hasNew {
			_ = db.Exec("UPDATE users SET wx_openid = wx_open_id WHERE (wx_openid IS NULL OR wx_openid = '') AND wx_open_id IS NOT NULL AND wx_open_id <> ''").Error
		}
	}

	if err := db.AutoMigrate(
		&model.Admin{},
		&model.Team{},
		&model.User{},
		&model.Task{},
		&model.Expense{},
		&model.InventoryItem{},
	); err != nil {
		return err
	}

	// 兼容旧库：允许 tasks.assignee_id 为空以支持任务大堂“未指定”任务
	_ = db.Exec("ALTER TABLE tasks ALTER COLUMN assignee_id DROP NOT NULL").Error
	// 兼容旧库：补齐历史任务的 end_date 默认值
	_ = db.Exec("UPDATE tasks SET end_date = task_date WHERE end_date IS NULL").Error
	return nil
}
