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
	ListYearMineAndActivity(ctx context.Context, teamID, userID uint64, yearStart, yearEnd time.Time, status string) ([]model.Task, error)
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

// ListByDateRange 查询可能展示在 [startDate, endDate] 内的任务候选集，再由服务层按单日展示规则精确归位。
func (r *taskRepo) ListByDateRange(ctx context.Context, teamID uint64, startDate, endDate time.Time, status string, carryOverToday *time.Time) ([]model.Task, error) {
	var tasks []model.Task
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")
	endExclusive := endDate.AddDate(0, 0, 1)

	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ?", teamID)

	if carryOverToday != nil {
		todayStr := carryOverToday.Format("2006-01-02")
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND is_activity = ? AND task_date <= ?) OR (status = ? AND completed_at >= ? AND completed_at < ?))",
			endStr, startStr,
			model.TaskStatusTodo, false, todayStr,
			model.TaskStatusDone, startDate, endExclusive,
		)
	} else {
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND completed_at >= ? AND completed_at < ?))",
			endStr, startStr,
			model.TaskStatusDone, startDate, endExclusive,
		)
	}

	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	err := q.Order("task_date ASC, priority DESC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

// ListYearMineAndActivity 查询指定年份内「当前成员自己的任务 + 全员可见的活动日」任务。
func (r *taskRepo) ListYearMineAndActivity(ctx context.Context, teamID, userID uint64, yearStart, yearEnd time.Time, status string) ([]model.Task, error) {
	var tasks []model.Task
	startStr := yearStart.Format("2006-01-02")
	endStr := yearEnd.Format("2006-01-02")

	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ? AND (assignee_id = ? OR is_activity = ?) AND task_date <= ? AND COALESCE(end_date, task_date) >= ?",
			teamID, userID, true, endStr, startStr)

	if status == model.TaskStatusTodo || status == model.TaskStatusDone {
		q = q.Where("status = ?", status)
	}
	err := q.Order("task_date ASC, is_activity DESC, priority DESC, created_at ASC").Find(&tasks).Error
	return tasks, err
}

// ListByDate 查询某一天可能展示的任务候选集（与月历规则完全一致）。
func (r *taskRepo) ListByDate(ctx context.Context, teamID uint64, date time.Time, isToday bool, status string, memberID *uint64) ([]model.Task, error) {
	var tasks []model.Task
	dateStr := date.Format("2006-01-02")
	nextDay := date.AddDate(0, 0, 1)

	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ?", teamID)

	if isToday {
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND is_activity = ? AND task_date <= ?) OR (status = ? AND completed_at >= ? AND completed_at < ?))",
			dateStr, dateStr,
			model.TaskStatusTodo, false, dateStr,
			model.TaskStatusDone, date, nextDay,
		)
	} else {
		q = q.Where(
			"((task_date <= ? AND COALESCE(end_date, task_date) >= ?) OR (status = ? AND completed_at >= ? AND completed_at < ?))",
			dateStr, dateStr,
			model.TaskStatusDone, date, nextDay,
		)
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

// ListHallTasks 查询任务大堂所属团队的非活动日任务（包含未完成与已完成），并保证未指定任务优先靠前。
func (r *taskRepo) ListHallTasks(ctx context.Context, teamID uint64, date *time.Time) ([]model.Task, error) {
	var tasks []model.Task
	q := r.db.WithContext(ctx).
		Preload("Creator").
		Preload("Assignee").
		Where("team_id = ? AND is_activity = ?", teamID, false)
	if date != nil {
		d := date.Format("2006-01-02")
		q = q.Where("task_date <= ? AND COALESCE(end_date, task_date) >= ?", d, d)
	}
	err := q.Order("CASE WHEN assignee_id IS NULL THEN 0 ELSE 1 END ASC, task_date ASC, priority DESC, created_at DESC").
		Find(&tasks).Error
	return tasks, err
}

// ClaimTask 使用单条条件 UPDATE 原子抢占「未指定」非活动日任务，防止多成员并发抢单冲突。
func (r *taskRepo) ClaimTask(ctx context.Context, taskID, teamID, userID uint64, claimedAt time.Time) (bool, error) {
	res := r.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("id = ? AND team_id = ? AND is_activity = ? AND assignee_id IS NULL AND status = ?",
			taskID, teamID, false, model.TaskStatusTodo).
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
