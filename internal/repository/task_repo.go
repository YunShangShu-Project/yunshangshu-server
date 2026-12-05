package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
)

type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id, teamID uint64) error
	FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.Task, error)
	ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, status string) ([]model.Task, error)
	ListByDate(ctx context.Context, teamID uint64, date time.Time, status string, memberID *uint64) ([]model.Task, error)
	CountPendingConfirm(ctx context.Context, teamID, assigneeID uint64) (int64, error)
}

type taskRepo struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepo{db: db}
}

func (r *taskRepo) Create(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *taskRepo) Update(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *taskRepo) Delete(ctx context.Context, id, teamID uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND team_id = ?", id, teamID).
		Delete(&model.Task{}).Error
}

func (r *taskRepo) FindByIDAndTeam(ctx context.Context, id, teamID uint64) (*model.Task, error) {
	var task model.Task
	err := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("id = ? AND team_id = ?", id, teamID).
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepo) ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, status string) ([]model.Task, error) {
	var tasks []model.Task
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ? AND task_date >= ? AND task_date <= ?", teamID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	err := q.Order("task_date ASC, priority DESC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

func (r *taskRepo) ListByDate(ctx context.Context, teamID uint64, date time.Time, status string, memberID *uint64) ([]model.Task, error) {
	var tasks []model.Task
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ? AND task_date = ?", teamID, date.Format("2006-01-02"))
	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	if memberID != nil && *memberID > 0 {
		q = q.Where("assignee_id = ?", *memberID)
	}
	err := q.Order("status DESC, priority DESC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

func (r *taskRepo) CountPendingConfirm(ctx context.Context, teamID, assigneeID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("team_id = ? AND assignee_id = ? AND is_dispatched = ? AND confirm_status = ?",
			teamID, assigneeID, true, model.ConfirmStatusPending).
		Count(&count).Error
	return count, err
}
