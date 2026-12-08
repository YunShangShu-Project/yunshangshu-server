package service

import (
	"testing"
	"time"

	"yunshanghua/internal/model"
)

func TestUnassignedTaskDTO(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	svc := NewTaskService(nil, nil, nil, loc)
	task := &model.Task{
		ID:           10,
		CreatorID:    1,
		AssigneeID:   nil,
		TaskDate:     time.Date(2026, 12, 5, 0, 0, 0, 0, loc),
		Content:      "公共待抢任务",
		Priority:     model.TaskPriorityHigh,
		IsDispatched: true,
		Status:       model.TaskStatusTodo,
		CreatedAt:    time.Date(2026, 12, 5, 10, 0, 0, 0, loc),
		Creator:      &model.User{ID: 1, Name: "林晓"},
	}

	dto := svc.toTaskDetailDTO(task, 2)
	if !dto.IsUnassigned {
		t.Fatalf("expected IsUnassigned=true")
	}
	if dto.AssigneeID != 0 || dto.AssigneeName != "未指定" || dto.IsMine {
		t.Fatalf("unexpected unassigned dto: %+v", dto)
	}
}

func TestSortHallTasksUnassignedFirst(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	uid := uint64(2)
	d1 := time.Date(2026, 12, 5, 0, 0, 0, 0, loc)
	d2 := time.Date(2026, 12, 6, 0, 0, 0, 0, loc)

	tasks := []model.Task{
		{ID: 1, AssigneeID: &uid, TaskDate: d1, Priority: model.TaskPriorityHigh, CreatedAt: d1},
		{ID: 2, AssigneeID: nil, TaskDate: d2, Priority: model.TaskPriorityLow, CreatedAt: d2},
		{ID: 3, AssigneeID: nil, TaskDate: d1, Priority: model.TaskPriorityHigh, CreatedAt: d1},
	}

	sortHallTasks(tasks, "todo", uid)

	if tasks[0].ID != 3 || tasks[1].ID != 2 || tasks[2].ID != 1 {
		t.Fatalf("expected order [3, 2, 1], got [%d, %d, %d]", tasks[0].ID, tasks[1].ID, tasks[2].ID)
	}
}

func TestMondayCalendarRange(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	// 2026-12-01 是周二，2026-12-31 是周四
	// 周一起始网格应从 2026-11-30（周一）开始，到 2027-01-03（周日）结束，共 35 天（5 周）
	first := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	start, end := mondayCalendarRange(first)

	if start.Format("2006-01-02") != "2026-11-30" {
		t.Fatalf("expected grid start 2026-11-30, got %s", start.Format("2006-01-02"))
	}
	if end.Format("2006-01-02") != "2027-01-03" {
		t.Fatalf("expected grid end 2027-01-03, got %s", end.Format("2006-01-02"))
	}
	if start.Weekday() != time.Monday {
		t.Fatalf("expected start weekday Monday, got %s", start.Weekday())
	}
	if end.Weekday() != time.Sunday {
		t.Fatalf("expected end weekday Sunday, got %s", end.Weekday())
	}
}

func TestFormatCents(t *testing.T) {
	if got := formatCents(842650); got != "8426.50" {
		t.Fatalf("expected 8426.50, got %s", got)
	}
	if got := formatCents(0); got != "0.00" {
		t.Fatalf("expected 0.00, got %s", got)
	}
}

func TestTaskAppearsOnCalendarDay(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	start := time.Date(2026, 12, 5, 0, 0, 0, 0, loc)
	end := time.Date(2026, 12, 7, 0, 0, 0, 0, loc)
	todayStr := "2026-12-08"

	todoTask := model.Task{
		TaskDate: start,
		EndDate:  &end,
		Status:   model.TaskStatusTodo,
	}

	// 区间内三天都应展示
	for _, d := range []string{"2026-12-05", "2026-12-06", "2026-12-07"} {
		if !taskAppearsOnCalendarDay(todoTask, d, todayStr) {
			t.Fatalf("expected todo range task to appear on %s", d)
		}
	}
	// 只要未完成，当天日期（2026-12-08）永远显示
	if !taskAppearsOnCalendarDay(todoTask, todayStr, todayStr) {
		t.Fatalf("expected unfinished task to carry over onto today %s", todayStr)
	}
	// 未来其他日期不展示
	if taskAppearsOnCalendarDay(todoTask, "2026-12-09", todayStr) {
		t.Fatalf("did not expect past task to appear on future day 2026-12-09")
	}

	// 已完成后不再延续到当天日期
	doneTask := model.Task{
		TaskDate: start,
		EndDate:  &end,
		Status:   model.TaskStatusDone,
	}
	if taskAppearsOnCalendarDay(doneTask, todayStr, todayStr) {
		t.Fatalf("did not expect completed task to carry over onto today %s", todayStr)
	}
}

func TestParseDateRangeValidation(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	svc := NewTaskService(nil, nil, nil, loc)

	s, e, err := svc.parseDateRange("2026-12-08", "2026-12-10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Format("2006-01-02") != "2026-12-08" || e.Format("2006-01-02") != "2026-12-10" {
		t.Fatalf("unexpected range: %s ~ %s", s.Format("2006-01-02"), e.Format("2006-01-02"))
	}

	if _, _, err := svc.parseDateRange("2026-12-10", "2026-12-08"); err == nil {
		t.Fatalf("expected error when end_date < task_date")
	}
}
