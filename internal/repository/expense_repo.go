package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
)

type ExpenseRepository interface {
	Create(ctx context.Context, expense *model.Expense) error
	Update(ctx context.Context, expense *model.Expense) error
	Delete(ctx context.Context, id, teamID uint64) error
	FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.Expense, error)
	ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, category string, spenderID *uint64) ([]model.Expense, error)
}

type expenseRepo struct {
	db *gorm.DB
}

func NewExpenseRepository(db *gorm.DB) ExpenseRepository {
	return &expenseRepo{db: db}
}

func (r *expenseRepo) Create(ctx context.Context, expense *model.Expense) error {
	return r.db.WithContext(ctx).Create(expense).Error
}

func (r *expenseRepo) Update(ctx context.Context, expense *model.Expense) error {
	return r.db.WithContext(ctx).Save(expense).Error
}

func (r *expenseRepo) Delete(ctx context.Context, id, teamID uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND team_id = ?", id, teamID).
		Delete(&model.Expense{}).Error
}

func (r *expenseRepo) FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.Expense, error) {
	var expense model.Expense
	err := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Spender").
		Where("id = ? AND team_id = ?", id, teamID).
		First(&expense).Error
	if err != nil {
		return nil, err
	}
	return &expense, nil
}

func (r *expenseRepo) ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, category string, spenderID *uint64) ([]model.Expense, error) {
	var expenses []model.Expense
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Spender").
		Where("team_id = ? AND expense_date >= ? AND expense_date <= ?", teamID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if category != "" && category != "全部" {
		q = q.Where("category = ?", category)
	}
	if spenderID != nil && *spenderID > 0 {
		q = q.Where("spender_id = ?", *spenderID)
	}
	err := q.Order("expense_date DESC, created_at DESC").Find(&expenses).Error
	return expenses, err
}
