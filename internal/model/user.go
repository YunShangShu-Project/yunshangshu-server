package model

import "time"

const (
	UserRoleAdmin  = "admin"
	UserRoleMember = "member"

	UserStatusDisabled int16 = 0
	UserStatusActive   int16 = 1
)

// User 团队成员白名单表（由 Web 管理后台手动添加）
type User struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID      uint64     `gorm:"not null;uniqueIndex:idx_users_team_phone,priority:1;index" json:"team_id"`
	Phone       string     `gorm:"type:varchar(20);not null;uniqueIndex:idx_users_team_phone,priority:2" json:"phone"`
	Name        string     `gorm:"type:varchar(50);not null" json:"name"`
	Title          string     `gorm:"type:varchar(60);not null;default:''" json:"title"`
	WxOpenID       *string    `gorm:"column:wx_openid;type:varchar(64);index" json:"-"`
	SubscribeQuota int        `gorm:"not null;default:0" json:"subscribe_quota"`
	Role           string     `gorm:"type:varchar(20);not null;default:'member'" json:"role"`
	Status      int16      `gorm:"type:smallint;not null;default:1" json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"not null" json:"updated_at"`

	Team *Team `gorm:"foreignKey:TeamID" json:"team,omitempty"`
}

func (User) TableName() string {
	return "users"
}

// ShortName 返回用于圆形头像的姓名首字。
func (u *User) ShortName() string {
	runes := []rune(u.Name)
	if len(runes) == 0 {
		return "成员"
	}
	return string(runes[0])
}
