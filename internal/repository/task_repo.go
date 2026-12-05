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
	ListHallTasks(ctx context.Context, teamID uint64, date *time.Time) ([]model.Task, error)
	ClaimTask(ctx context.Context, taskID, teamID, userID uint64, claimedAt time.Time) (bool, error)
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

// ListHallTasks 查询任务大堂未完成任务，并保证「未指定（assignee_id IS NULL）」任务严格排在最前面。
func (r *taskRepo) ListHallTasks(ctx context.Context, teamID uint64, date *time.Time) ([]model.Task, error) {
	var tasks []model.Task
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ? AND status = ?", teamID, model.TaskStatusTodo)
	if date != nil {
		q = q.Where("task_date = ?", date.Format("2006-01-02"))
	}
	err := q.Order("CASE WHEN assignee_id IS NULL THEN 0 ELSE 1 END ASC, task_date ASC, priority DESC, created_at DESC").
		Find(&tasks).Error
	return tasks, err
}

// ClaimTask 使用单条条件 UPDATE 原子抢占「未指定」任务，防止多成员并发抢单冲突。
func (r *taskRepo) ClaimTask(ctx context.Context, taskID, teamID, userID uint64, claimedAt time.Time) (bool, error) {
	res := r.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("id = ? AND team_id = ? AND assignee_id IS NULL AND status = ?", taskID, teamID, model.TaskStatusTodo).
		Updates(map[string]any{
			"assignee_id":    userID,
			"confirm_status": model.ConfirmStatusConfirmed,
			"confirmed_at":   claimedAt,
			"updated_at":     claimedAt,
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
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
