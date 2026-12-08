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
	ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, status string, carryOverToday *time.Time) ([]model.Task, error)
	ListByDate(ctx context.Context, teamID uint64, date time.Time, isToday bool, status string, memberID *uint64) ([]model.Task, error)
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

// ListByDateRange 查询与 [startDate, endDate] 存在日期区间重叠的任务；
// 当 carryOverToday 非空时，同时包含所有截至当天仍未完成（status='todo' 且 task_date <= today）的任务。
func (r *taskRepo) ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, status string, carryOverToday *time.Time) ([]model.Task, error) {
	var tasks []model.Task
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ?", teamID)

	if carryOverToday != nil {
		todayStr := carryOverToday.Format("2006-01-02")
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND task_date <= ?))",
			endStr, startStr, model.TaskStatusTodo, todayStr,
		)
	} else {
		q = q.Where("task_date <= ? AND COALESCE(end_date, task_date) >= ?", endStr, startStr)
	}

	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	err := q.Order("task_date ASC, priority DESC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

// ListByDate 查询某一天生效的任务：
// - 日期区间覆盖当天（task_date <= date <= COALESCE(end_date, task_date)）
// - 若 isToday 为 true，额外始终包含所有截至当天仍未完成（status='todo' 且 task_date <= date）的任务。
func (r *taskRepo) ListByDate(ctx context.Context, teamID uint64, date time.Time, isToday bool, status string, memberID *uint64) ([]model.Task, error) {
	var tasks []model.Task
	dateStr := date.Format("2006-01-02")

	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ?", teamID)

	if isToday {
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND task_date <= ?))",
			dateStr, dateStr, model.TaskStatusTodo, dateStr,
		)
	} else {
		q = q.Where("task_date <= ? AND COALESCE(end_date, task_date) >= ?", dateStr, dateStr)
	}

	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	if memberID != nil && *memberID > 0 {
		q = q.Where("assignee_id = ?", *memberID)
	}
	err := q.Order("status DESC, priority DESC, task_date ASC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

// ListHallTasks 查询任务大堂所属团队的任务（包含未完成与已完成），并保证未指定任务优先靠前。
func (r *taskRepo) ListHallTasks(ctx context.Context, teamID uint64, date *time.Time) ([]model.Task, error) {
	var tasks []model.Task
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ?", teamID)
	if date != nil {
		d := date.Format("2006-01-02")
		q = q.Where("task_date <= ? AND COALESCE(end_date, task_date) >= ?", d, d)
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
