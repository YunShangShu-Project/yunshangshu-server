package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	TaskPriorityLow    int16 = 1
	TaskPriorityMedium int16 = 2
	TaskPriorityHigh   int16 = 3

	TaskStatusTodo = "todo"
	TaskStatusDone = "done"

	ConfirmStatusNone      = "none"
	ConfirmStatusPending   = "pending"
	ConfirmStatusConfirmed = "confirmed"
)

// Task 团队事务表（涵盖自主新增、定向派遣与任务大堂未指定待抢任务）
type Task struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID        uint64         `gorm:"not null;index:idx_tasks_team_date_status,priority:1" json:"team_id"`
	CreatorID     uint64         `gorm:"not null;index" json:"creator_id"`
	AssigneeID    *uint64        `gorm:"index:idx_tasks_assignee_confirm,priority:1" json:"assignee_id"`
	TaskDate      time.Time      `gorm:"type:date;not null;index:idx_tasks_team_date_status,priority:2" json:"task_date"`
	EndDate       *time.Time     `gorm:"type:date;index" json:"end_date,omitempty"`
	Content       string         `gorm:"type:text;not null" json:"content"`
	Priority      int16          `gorm:"type:smallint;not null;default:2" json:"priority"`
	IsActivity    bool           `gorm:"not null;default:false;index" json:"is_activity"`
	IsDispatched  bool           `gorm:"not null;default:false" json:"is_dispatched"`
	ConfirmStatus string         `gorm:"type:varchar(20);not null;default:'none';index:idx_tasks_assignee_confirm,priority:2" json:"confirm_status"`
	ConfirmedAt   *time.Time     `json:"confirmed_at,omitempty"`
	Status        string         `gorm:"type:varchar(20);not null;default:'todo';index:idx_tasks_team_date_status,priority:3" json:"status"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	CreatedAt     time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Creator  *User `gorm:"foreignKey:CreatorID" json:"-"`
	Assignee *User `gorm:"foreignKey:AssigneeID" json:"-"`
}

func (Task) TableName() string {
	return "tasks"
}

// EffectiveEndDate 返回任务生效的结束日期（为空或早于开始日期时回退为开始日期）。
func (t *Task) EffectiveEndDate() time.Time {
	if t.EndDate != nil && t.EndDate.Format("2006-01-02") >= t.TaskDate.Format("2006-01-02") {
		return *t.EndDate
	}
	return t.TaskDate
}

func PriorityToCode(p int16) string {
	switch p {
	case TaskPriorityHigh:
		return "high"
	case TaskPriorityLow:
		return "low"
	default:
		return "medium"
	}
}

func PriorityToLabel(p int16) string {
	switch p {
	case TaskPriorityHigh:
		return "高 · 紧急"
	case TaskPriorityLow:
		return "低 · 普通"
	default:
		return "中 · 重要"
	}
}

func ParsePriority(code string) (int16, bool) {
	switch code {
	case "high", "3":
		return TaskPriorityHigh, true
	case "medium", "2", "":
		return TaskPriorityMedium, true
	case "low", "1":
		return TaskPriorityLow, true
	default:
		return 0, false
	}
}
