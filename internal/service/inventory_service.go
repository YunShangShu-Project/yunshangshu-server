package service

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
)

var defaultInventoryCategories = []string{"食材", "饮品", "物品", "耗材", "其他"}

type InventoryItemDTO struct {
	ID            uint64  `json:"id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	CategoryShort string  `json:"category_short"`
	Quantity      float64 `json:"quantity"`
	QuantityText  string  `json:"quantity_text"`
	Unit          string  `json:"unit"`
	Remark        string  `json:"remark"`
	IsOutOfStock  bool    `json:"is_out_of_stock"`
	UpdatedByName string  `json:"updated_by_name"`
	UpdatedAt     string  `json:"updated_at"`
}

type InventoryListResponse struct {
	Total           int                `json:"total"`
	OutOfStockCount int                `json:"out_of_stock_count"`
	Categories      []string           `json:"categories"`
	Items           []InventoryItemDTO `json:"items"`
}

type CreateInventoryRequest struct {
	Name     string  `json:"name" binding:"required"`
	Category string  `json:"category"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	Remark   string  `json:"remark"`
}

type UpdateInventoryRequest struct {
	Name     string  `json:"name" binding:"required"`
	Category string  `json:"category"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	Remark   string  `json:"remark"`
}

// UpdateInventoryQuantityRequest 支持直接指定数量（quantity）或增减步进（delta）。
type UpdateInventoryQuantityRequest struct {
	Quantity *float64 `json:"quantity"`
	Delta    *float64 `json:"delta"`
}

type InventoryService struct {
	inventoryRepo repository.InventoryRepository
	loc           *time.Location
}

func NewInventoryService(inventoryRepo repository.InventoryRepository, loc *time.Location) *InventoryService {
	if loc == nil {
		loc = time.Local
	}
	return &InventoryService{
		inventoryRepo: inventoryRepo,
		loc:           loc,
	}
}

func (s *InventoryService) List(ctx context.Context, teamID uint64, category, keyword string) (*InventoryListResponse, error) {
	// 拉取全量用于收集自定义分类与缺货统计
	allItems, err := s.inventoryRepo.ListByTeam(ctx, teamID, "", "")
	if err != nil {
		return nil, err
	}

	catSet := make(map[string]struct{})
	categories := make([]string, 0, len(defaultInventoryCategories)+4)
	for _, c := range defaultInventoryCategories {
		catSet[c] = struct{}{}
		categories = append(categories, c)
	}

	outOfStockCount := 0
	for i := range allItems {
		if allItems[i].Quantity <= 0 {
			outOfStockCount++
		}
		if c := strings.TrimSpace(allItems[i].Category); c != "" {
			if _, exists := catSet[c]; !exists {
				catSet[c] = struct{}{}
				categories = append(categories, c)
			}
		}
	}

	filtered := allItems
	if (strings.TrimSpace(category) != "" && category != "全部") || strings.TrimSpace(keyword) != "" {
		filtered, err = s.inventoryRepo.ListByTeam(ctx, teamID, category, keyword)
		if err != nil {
			return nil, err
		}
	}

	items := make([]InventoryItemDTO, 0, len(filtered))
	for i := range filtered {
		items = append(items, s.toDTO(&filtered[i]))
	}

	return &InventoryListResponse{
		Total:           len(items),
		OutOfStockCount: outOfStockCount,
		Categories:      categories,
		Items:           items,
	}, nil
}

func (s *InventoryService) Create(ctx context.Context, teamID, userID uint64, req CreateInventoryRequest) (*InventoryItemDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "名称不能为空且不超过 100 字")
	}
	if req.Quantity < 0 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "数量不能为负数")
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "物品"
	}
	if len([]rune(category)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "分类名称不超过 50 字")
	}

	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "个"
	}
	if len([]rune(unit)) > 20 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "单位不超过 20 字")
	}

	remark := strings.TrimSpace(req.Remark)
	if len([]rune(remark)) > 300 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "备注不超过 300 字")
	}

	item := &model.InventoryItem{
		TeamID:      teamID,
		CreatorID:   userID,
		UpdatedByID: userID,
		Name:        name,
		Category:    category,
		Quantity:    roundQuantity(req.Quantity),
		Unit:        unit,
		Remark:      remark,
	}

	if err := s.inventoryRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	loaded, err := s.inventoryRepo.FindByIDAndTeam(ctx, item.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toDTO(loaded)
	return &dto, nil
}

func (s *InventoryService) Update(ctx context.Context, teamID, userID, itemID uint64, req UpdateInventoryRequest) (*InventoryItemDTO, error) {
	item, err := s.inventoryRepo.FindByIDAndTeam(ctx, itemID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "名称不能为空且不超过 100 字")
	}
	if req.Quantity < 0 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "数量不能为负数")
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "物品"
	}
	if len([]rune(category)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "分类名称不超过 50 字")
	}

	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "个"
	}
	if len([]rune(unit)) > 20 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "单位不超过 20 字")
	}

	remark := strings.TrimSpace(req.Remark)
	if len([]rune(remark)) > 300 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "备注不超过 300 字")
	}

	item.Name = name
	item.Category = category
	item.Quantity = roundQuantity(req.Quantity)
	item.Unit = unit
	item.Remark = remark
	item.UpdatedByID = userID

	if err := s.inventoryRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	loaded, err := s.inventoryRepo.FindByIDAndTeam(ctx, item.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toDTO(loaded)
	return &dto, nil
}

func (s *InventoryService) UpdateQuantity(ctx context.Context, teamID, userID, itemID uint64, req UpdateInventoryQuantityRequest) (*InventoryItemDTO, error) {
	if req.Quantity == nil && req.Delta == nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "请提供 quantity 或 delta 参数")
	}

	if req.Quantity != nil {
		if *req.Quantity < 0 {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "库存数量不能小于 0")
		}
		item, err := s.inventoryRepo.FindByIDAndTeam(ctx, itemID, teamID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		item.Quantity = roundQuantity(*req.Quantity)
		item.UpdatedByID = userID
		if err := s.inventoryRepo.Update(ctx, item); err != nil {
			return nil, err
		}
	} else if req.Delta != nil {
		updated, err := s.inventoryRepo.AdjustQuantity(ctx, itemID, teamID, userID, *req.Delta, time.Now().In(s.loc))
		if err != nil {
			return nil, err
		}
		if !updated {
			return nil, ErrNotFound
		}
	}

	loaded, err := s.inventoryRepo.FindByIDAndTeam(ctx, itemID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	dto := s.toDTO(loaded)
	return &dto, nil
}

func (s *InventoryService) Delete(ctx context.Context, teamID, itemID uint64) error {
	if _, err := s.inventoryRepo.FindByIDAndTeam(ctx, itemID, teamID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.inventoryRepo.Delete(ctx, itemID, teamID)
}

func (s *InventoryService) toDTO(item *model.InventoryItem) InventoryItemDTO {
	updatedByName := ""
	if item.UpdatedBy != nil {
		updatedByName = item.UpdatedBy.Name
	} else if item.Creator != nil {
		updatedByName = item.Creator.Name
	}

	catShort := "物"
	if runes := []rune(item.Category); len(runes) > 0 {
		catShort = string(runes[0])
	}

	qty := roundQuantity(item.Quantity)
	return InventoryItemDTO{
		ID:            item.ID,
		Name:          item.Name,
		Category:      item.Category,
		CategoryShort: catShort,
		Quantity:      qty,
		QuantityText:  formatQuantity(qty),
		Unit:          item.Unit,
		Remark:        item.Remark,
		IsOutOfStock:  qty <= 0,
		UpdatedByName: updatedByName,
		UpdatedAt:     item.UpdatedAt.In(s.loc).Format("01-02 15:04"),
	}
}

func roundQuantity(v float64) float64 {
	return math.Round(v*100) / 100
}

func formatQuantity(v float64) string {
	rounded := roundQuantity(v)
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}
