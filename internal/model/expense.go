package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// StringSlice 以 JSONB 存储消费凭证图片 URL 列表。
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringSlice) Scan(value any) error {
	if value == nil {
		*s = StringSlice{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("unsupported type for StringSlice")
	}
	if len(bytes) == 0 {
		*s = StringSlice{}
		return nil
	}
	return json.Unmarshal(bytes, s)
}

// Expense 团队消费记录表
type Expense struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID      uint64         `gorm:"not null;index:idx_expenses_team_date,priority:1" json:"team_id"`
	CreatorID   uint64         `gorm:"not null;index" json:"creator_id"`
	SpenderID   uint64         `gorm:"not null;index" json:"spender_id"`
	ExpenseDate time.Time      `gorm:"type:date;not null;index:idx_expenses_team_date,priority:2" json:"expense_date"`
	AmountCents int64          `gorm:"not null" json:"amount_cents"`
	Category    string         `gorm:"type:varchar(50);not null;index" json:"category"`
	Remark      string         `gorm:"type:text;not null" json:"remark"`
	Attachments StringSlice    `gorm:"type:jsonb;not null;default:'[]'" json:"attachments"`
	CreatedAt   time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Creator *User `gorm:"foreignKey:CreatorID" json:"-"`
	Spender *User `gorm:"foreignKey:SpenderID" json:"-"`
}

func (Expense) TableName() string {
	return "expenses"
}
