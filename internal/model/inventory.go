package model

import (
	"time"

	"gorm.io/gorm"
)

// InventoryItem 团队库存表（支持食材、物品、耗材等任意库存录入与数量维护）
type InventoryItem struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID      uint64         `gorm:"not null;index:idx_inventory_team_updated,priority:1" json:"team_id"`
	CreatorID   uint64         `gorm:"not null;index" json:"creator_id"`
	UpdatedByID uint64         `gorm:"not null;index" json:"updated_by_id"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Category    string         `gorm:"type:varchar(50);not null;default:'物品';index" json:"category"`
	Quantity    float64        `gorm:"type:numeric(12,2);not null;default:0" json:"quantity"`
	Unit        string         `gorm:"type:varchar(20);not null;default:'个'" json:"unit"`
	Remark      string         `gorm:"type:text;not null;default:''" json:"remark"`
	CreatedAt   time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"not null;index:idx_inventory_team_updated,priority:2" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Creator   *User `gorm:"foreignKey:CreatorID" json:"-"`
	UpdatedBy *User `gorm:"foreignKey:UpdatedByID" json:"-"`
}

func (InventoryItem) TableName() string {
	return "inventory_items"
}
