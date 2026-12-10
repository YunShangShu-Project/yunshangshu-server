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
	start := time.Date(2026, 12, 8, 0, 0, 0, 0, loc)
	end := time.Date(2026, 12, 12, 0, 0, 0, 0, loc)
	todayStr := "2026-12-10"

	// 1. 已开始的未完成区间任务：在月历中只显示一次，即当天（2026-12-10），不在发布日/其他天重复显示
	todoTask := model.Task{
		TaskDate: start,
		EndDate:  &end,
		Status:   model.TaskStatusTodo,
	}
	for _, d := range []string{"2026-12-08", "2026-12-09", "2026-12-11", "2026-12-12"} {
		if taskAppearsOnCalendarDay(todoTask, d, todayStr, loc) {
			t.Fatalf("did not expect active todo task to duplicate on %s (should only show on today %s)", d, todayStr)
		}
	}
	if !taskAppearsOnCalendarDay(todoTask, todayStr, todayStr, loc) {
		t.Fatalf("expected unfinished task to appear once on today %s", todayStr)
	}

	// 2. 尚未开始的未来任务：只在开始日期显示一次
	futureStart := time.Date(2026, 12, 15, 0, 0, 0, 0, loc)
	futureEnd := time.Date(2026, 12, 17, 0, 0, 0, 0, loc)
	futureTask := model.Task{
		TaskDate: futureStart,
		EndDate:  &futureEnd,
		Status:   model.TaskStatusTodo,
	}
	if !taskAppearsOnCalendarDay(futureTask, "2026-12-15", todayStr, loc) {
		t.Fatalf("expected future task to appear on its start date 2026-12-15")
	}
	if taskAppearsOnCalendarDay(futureTask, "2026-12-16", todayStr, loc) || taskAppearsOnCalendarDay(futureTask, todayStr, todayStr, loc) {
		t.Fatalf("did not expect future task to appear on non-start days")
	}

	// 3. 已完成任务：仅在完成当天显示一次
	completedAt := time.Date(2026, 12, 9, 18, 0, 0, 0, loc)
	doneTask := model.Task{
		TaskDate:    start,
		EndDate:     &end,
		Status:      model.TaskStatusDone,
		CompletedAt: &completedAt,
	}
	if !taskAppearsOnCalendarDay(doneTask, "2026-12-09", todayStr, loc) {
		t.Fatalf("expected completed task to appear on completion day 2026-12-09")
	}
	if taskAppearsOnCalendarDay(doneTask, todayStr, todayStr, loc) || taskAppearsOnCalendarDay(doneTask, "2026-12-08", todayStr, loc) {
		t.Fatalf("did not expect completed task to appear on other days")
	}

	// 4. 活动日：按实际活动日期区间展示
	actStart := time.Date(2026, 12, 8, 0, 0, 0, 0, loc)
	actEnd := time.Date(2026, 12, 9, 0, 0, 0, 0, loc)
	activity := model.Task{
		TaskDate:   actStart,
		EndDate:    &actEnd,
		IsActivity: true,
		Status:     model.TaskStatusTodo,
	}
	if !taskAppearsOnCalendarDay(activity, "2026-12-08", todayStr, loc) || !taskAppearsOnCalendarDay(activity, "2026-12-09", todayStr, loc) {
		t.Fatalf("expected activity day to appear across its date range")
	}
	if taskAppearsOnCalendarDay(activity, todayStr, todayStr, loc) {
		t.Fatalf("did not expect past activity day to carry over to today")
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

func TestFormatShortChineseDateRange(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	d1 := time.Date(2026, 2, 1, 0, 0, 0, 0, loc)
	d2 := time.Date(2026, 2, 2, 0, 0, 0, 0, loc)
	d3 := time.Date(2026, 3, 5, 0, 0, 0, 0, loc)

	if got := formatShortChineseDateRange(d1, d1); got != "2月1日" {
		t.Fatalf("expected 2月1日, got %s", got)
	}
	if got := formatShortChineseDateRange(d1, d2); got != "2月1-2日" {
		t.Fatalf("expected 2月1-2日, got %s", got)
	}
	if got := formatShortChineseDateRange(d1, d3); got != "2月1日-3月5日" {
		t.Fatalf("expected 2月1日-3月5日, got %s", got)
	}
}

func TestBuildDispatchSubscribeData(t *testing.T) {
	data := buildDispatchSubscribeData(DispatchNotifyPayload{
		Content:      "这是一条非常长的测试待办事项提醒内容超过二十个字符截断检查\n第二行",
		Remark:       "由林晓发起 · 紧急",
		CreatedTime:  "2026年12月10日 14:56",
		DueTime:      "2026年12月12日 23:59",
		AssigneeName: "陈默",
	})

	if len([]rune(data["thing2"]["value"])) > 20 {
		t.Fatalf("thing2 exceeds 20 runes: %q", data["thing2"]["value"])
	}
	if data["thing4"]["value"] != "由林晓发起 · 紧急" {
		t.Fatalf("unexpected thing4: %q", data["thing4"]["value"])
	}
	if data["time9"]["value"] != "2026年12月10日 14:56" {
		t.Fatalf("unexpected time9: %q", data["time9"]["value"])
	}
	if data["time3"]["value"] != "2026年12月12日 23:59" {
		t.Fatalf("unexpected time3: %q", data["time3"]["value"])
	}
	if data["thing18"]["value"] != "陈默" {
		t.Fatalf("unexpected thing18: %q", data["thing18"]["value"])
	}

	if !(&WeChatAPIError{ErrCode: 43101, ErrMsg: "user refuse"}).IsQuotaExhausted() {
		t.Fatalf("expected 43101 to be treated as quota exhausted")
	}
	if (&WeChatAPIError{ErrCode: 47003, ErrMsg: "argument invalid"}).IsQuotaExhausted() {
		t.Fatalf("did not expect 47003 to be treated as quota exhausted")
	}
}

func TestRollingYearMonths(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)

	// 12 月：应展示 2026-12 ~ 2027-11 共 12 个月
	decMonths := rollingYearMonths(time.Date(2026, 12, 10, 0, 0, 0, 0, loc), loc)
	if len(decMonths) != 12 {
		t.Fatalf("expected 12 months, got %d", len(decMonths))
	}
	if decMonths[0].Format("2006-01") != "2026-12" || decMonths[1].Format("2006-01") != "2027-01" || decMonths[11].Format("2006-01") != "2027-11" {
		t.Fatalf("unexpected dec rolling months: first=%s second=%s last=%s",
			decMonths[0].Format("2006-01"), decMonths[1].Format("2006-01"), decMonths[11].Format("2006-01"))
	}

	// 4 月：应展示 2026-04 ~ 2027-03
	aprMonths := rollingYearMonths(time.Date(2026, 4, 20, 0, 0, 0, 0, loc), loc)
	if aprMonths[0].Format("2006-01") != "2026-04" || aprMonths[11].Format("2006-01") != "2027-03" {
		t.Fatalf("unexpected apr rolling months: first=%s last=%s",
			aprMonths[0].Format("2006-01"), aprMonths[11].Format("2006-01"))
	}

	// 1 月：应展示 2026-01 ~ 2026-12
	janMonths := rollingYearMonths(time.Date(2026, 1, 1, 0, 0, 0, 0, loc), loc)
	if janMonths[0].Format("2006-01") != "2026-01" || janMonths[11].Format("2006-01") != "2026-12" {
		t.Fatalf("unexpected jan rolling months: first=%s last=%s",
			janMonths[0].Format("2006-01"), janMonths[11].Format("2006-01"))
	}
}
