package model

import "time"

const (
	AdminStatusDisabled int16 = 0
	AdminStatusActive   int16 = 1
)

// Admin 超级管理员表（账号仅由服务端脚本创建，用于小程序隐藏入口登录后台）
type Admin struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"type:varchar(255);not null" json:"-"`
	Status       int16      `gorm:"type:smallint;not null;default:1" json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"not null" json:"updated_at"`
}

func (Admin) TableName() string {
	return "admins"
}
