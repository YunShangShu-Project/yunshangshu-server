package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
)

type InventoryRepository interface {
	Create(ctx context.Context, item *model.InventoryItem) error
	Update(ctx context.Context, item *model.InventoryItem) error
	Delete(ctx context.Context, id, teamID uint64) error
	FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.InventoryItem, error)
	ListByTeam(ctx context.Context, teamID uint64, category, keyword string) ([]model.InventoryItem, error)
	AdjustQuantity(ctx context.Context, id, teamID, updatedByID uint64, delta float64, updatedAt time.Time) (bool, error)
}

type inventoryRepo struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepo{db: db}
}

func (r *inventoryRepo) Create(ctx context.Context, item *model.InventoryItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *inventoryRepo) Update(ctx context.Context, item *model.InventoryItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *inventoryRepo) Delete(ctx context.Context, id, teamID uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND team_id = ?", id, teamID).
		Delete(&model.InventoryItem{}).Error
}

func (r *inventoryRepo) FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.InventoryItem, error) {
	var item model.InventoryItem
	err := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("UpdatedBy").
		Where("id = ? AND team_id = ?", id, teamID).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *inventoryRepo) ListByTeam(ctx context.Context, teamID uint64, category, keyword string) ([]model.InventoryItem, error) {
	var items []model.InventoryItem
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("UpdatedBy").
		Where("team_id = ?", teamID)

	if cat := strings.TrimSpace(category); cat != "" && cat != "全部" {
		q = q.Where("category = ?", cat)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name ILIKE ? OR remark ILIKE ? OR category ILIKE ?", like, like, like)
	}

	err := q.Order("updated_at DESC, id DESC").Find(&items).Error
	return items, err
}

// AdjustQuantity 原子增减库存数量，最低钳位为 0。
func (r *inventoryRepo) AdjustQuantity(ctx context.Context, id, teamID, updatedByID uint64, delta float64, updatedAt time.Time) (bool, error) {
	res := r.db.WithContext(ctx).
		Model(&model.InventoryItem{}).
		Where("id = ? AND team_id = ?", id, teamID).
		Updates(map[string]any{
			"quantity":      gorm.Expr("GREATEST(ROUND((quantity + ?)::numeric, 2), 0)", delta),
			"updated_by_id": updatedByID,
			"updated_at":    updatedAt,
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
