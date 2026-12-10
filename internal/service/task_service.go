package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
)

const defaultCalendarPreviewLimit = 4

type CalendarMiniTaskDTO struct {
	ID           uint64 `json:"id"`
	Title        string `json:"title"`
	Priority     string `json:"priority"`
	AssigneeName string `json:"assignee_name"`
	IsActivity   bool   `json:"is_activity"`
	IsUnassigned bool   `json:"is_unassigned"`
	IsMine       bool   `json:"is_mine"`
	IsDispatched bool   `json:"is_dispatched"`
	IsOverdue    bool   `json:"is_overdue"`
}

type CalendarDayDTO struct {
	Date           string                `json:"date"`
	Day            int                   `json:"day"`
	IsCurrentMonth bool                  `json:"is_current_month"`
	IsToday        bool                  `json:"is_today"`
	TotalCount     int                   `json:"total_count"`
	OverflowCount  int                   `json:"overflow_count"`
	VisibleTasks   []CalendarMiniTaskDTO `json:"visible_tasks"`
}

type CalendarResponse struct {
	Month     string           `json:"month"`
	Status    string           `json:"status"`
	StartDate string           `json:"start_date"`
	EndDate   string           `json:"end_date"`
	Days      []CalendarDayDTO `json:"days"`
}

type TaskDetailDTO struct {
	ID             uint64 `json:"id"`
	TaskDate       string `json:"task_date"`
	EndDate        string `json:"end_date"`
	DateRangeLabel string `json:"date_range_label"`
	IsOverdue      bool   `json:"is_overdue"`
	Content        string `json:"content"`
	Priority       string `json:"priority"`
	PriorityLabel  string `json:"priority_label"`
	CreatorID      uint64 `json:"creator_id"`
	CreatorName    string `json:"creator_name"`
	AssigneeID     uint64 `json:"assignee_id"`
	AssigneeName   string `json:"assignee_name"`
	AssigneeShort  string `json:"assignee_short"`
	IsActivity     bool   `json:"is_activity"`
	IsUnassigned   bool   `json:"is_unassigned"`
	IsMine         bool   `json:"is_mine"`
	IsDispatched   bool   `json:"is_dispatched"`
	DispatcherName string `json:"dispatcher_name"`
	ConfirmStatus  string `json:"confirm_status"`
	ConfirmedAt    string `json:"confirmed_at"`
	Status         string `json:"status"`
	CompletedAt    string `json:"completed_at"`
	CreatedAt      string `json:"created_at"`
}

type DayTaskSummary struct {
	Total int `json:"total"`
	Todo  int `json:"todo"`
	Done  int `json:"done"`
}

type DayTasksResponse struct {
	Date    string          `json:"date"`
	Summary DayTaskSummary  `json:"summary"`
	Items   []TaskDetailDTO `json:"items"`
}

type HallTasksResponse struct {
	Scope           string          `json:"scope"`
	Total           int             `json:"total"`
	TodoCount       int             `json:"todo_count"`
	UnassignedCount int             `json:"unassigned_count"`
	DoneCount       int             `json:"done_count"`
	MineCount       int             `json:"mine_count"`
	Items           []TaskDetailDTO `json:"items"`
}

type YearTaskItemDTO struct {
	ID                 uint64 `json:"id"`
	Seq                int    `json:"seq"`
	Content            string `json:"content"`
	Priority           string `json:"priority"`
	PriorityShortLabel string `json:"priority_short_label"`
	IsActivity         bool   `json:"is_activity"`
	IsMine             bool   `json:"is_mine"`
	TaskDate           string `json:"task_date"`
	EndDate            string `json:"end_date"`
	ShortDateLabel     string `json:"short_date_label"`
	Status             string `json:"status"`
}

type YearMonthGroupDTO struct {
	Year           int               `json:"year"`
	YearLabel      string            `json:"year_label"`
	ShowYear       bool              `json:"show_year"`
	Month          int               `json:"month"`
	MonthKey       string            `json:"month_key"`
	MonthLabel     string            `json:"month_label"`
	IsCurrentMonth bool              `json:"is_current_month"`
	ItemCount      int               `json:"item_count"`
	Items          []YearTaskItemDTO `json:"items"`
}

type YearCalendarResponse struct {
	Year       int                 `json:"year"`
	RangeLabel string              `json:"range_label"`
	Status     string              `json:"status"`
	Months     []YearMonthGroupDTO `json:"months"`
}

type CreateActivityRequest struct {
	TaskDate string `json:"task_date"`
	EndDate  string `json:"end_date"`
	Content  string `json:"content" binding:"required"`
	Priority string `json:"priority"`
}

type CreateTaskRequest struct {
	TaskDate string `json:"task_date"`
	EndDate  string `json:"end_date"`
	Content  string `json:"content" binding:"required"`
	Priority string `json:"priority"`
}

// DispatchTaskRequest 发布任务请求；支持日期区间（task_date ~ end_date），AssigneeID 为空或 0 表示「未指定」。
type DispatchTaskRequest struct {
	AssigneeID *uint64 `json:"assignee_id"`
	TaskDate   string  `json:"task_date"`
	EndDate    string  `json:"end_date"`
	Content    string  `json:"content" binding:"required"`
	Priority   string  `json:"priority"`
}

type UpdateTaskRequest struct {
	TaskDate string `json:"task_date"`
	EndDate  string `json:"end_date"`
	Content  string `json:"content" binding:"required"`
	Priority string `json:"priority"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type TaskService struct {
	taskRepo repository.TaskRepository
	userRepo repository.UserRepository
	wxClient WeChatClient
	loc      *time.Location
}

func NewTaskService(
	taskRepo repository.TaskRepository,
	userRepo repository.UserRepository,
	wxClient WeChatClient,
	loc *time.Location,
) *TaskService {
	if loc == nil {
		loc = time.Local
	}
	return &TaskService{
		taskRepo: taskRepo,
		userRepo: userRepo,
		wxClient: wxClient,
		loc:      loc,
	}
}

func assigneeMatches(assigneeID *uint64, target uint64) bool {
	return assigneeID != nil && *assigneeID == target
}

func (s *TaskService) todayDate() time.Time {
	now := time.Now().In(s.loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.loc)
}

// taskAppearsOnCalendarDay 判断任务是否应展示在指定日历日期格中（确保非活动日任务在月历中只显示一次，不重复出现）：
// 1) 活动日（is_activity=true）：按其实际活动日期区间 [task_date, end_date] 展示；
// 2) 已完成普通任务（status='done'）：仅在其完成当天（无完成时间则回退到开始日期）展示一次；
// 3) 未完成普通任务（status='todo'）：
//    - 开始日期不晚于当天（task_date <= today）：只显示一次，固定显示在「当天（today）」；
//    - 尚未开始的未来任务（task_date > today）：只显示一次，显示在其开始日期（task_date）。
func taskAppearsOnCalendarDay(task model.Task, dayStr, todayStr string, loc *time.Location) bool {
	startStr := task.TaskDate.Format("2006-01-02")
	endStr := task.EffectiveEndDate().Format("2006-01-02")

	if task.IsActivity {
		return dayStr >= startStr && dayStr <= endStr
	}

	if task.Status == model.TaskStatusDone {
		doneDay := startStr
		if task.CompletedAt != nil {
			if loc == nil {
				loc = time.Local
			}
			doneDay = task.CompletedAt.In(loc).Format("2006-01-02")
		}
		return dayStr == doneDay
	}

	if startStr <= todayStr {
		return dayStr == todayStr
	}
	return dayStr == startStr
}

// GetCalendar 返回以「周一」为起始日的整月日历网格及每日最多 previewLimit 条事务预览。
// 只要未完成，「年历」中的“当天日期”格子永远显示所有未完成任务（含已超期未完成任务）。
func (s *TaskService) GetCalendar(
	ctx context.Context,
	teamID, currentUserID uint64,
	monthStr, status string,
	previewLimit int,
) (*CalendarResponse, error) {
	today := s.todayDate()
	todayStr := today.Format("2006-01-02")
	if strings.TrimSpace(monthStr) == "" {
		monthStr = today.Format("2006-01")
	}

	firstOfMonth, err := time.ParseInLocation("2006-01", monthStr, s.loc)
	if err != nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "月份格式需为 YYYY-MM，例如 2026-12")
	}

	if status == "" {
		status = model.TaskStatusTodo
	}
	if status != model.TaskStatusTodo && status != model.TaskStatusDone {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "状态参数仅支持 todo 或 done")
	}

	if previewLimit <= 0 || previewLimit > 10 {
		previewLimit = defaultCalendarPreviewLimit
	}

	gridStart, gridEnd := mondayCalendarRange(firstOfMonth)
	gridStartStr := gridStart.Format("2006-01-02")
	gridEndStr := gridEnd.Format("2006-01-02")

	var carryOverToday *time.Time
	if status == model.TaskStatusTodo && todayStr >= gridStartStr && todayStr <= gridEndStr {
		carryOverToday = &today
	}

	tasks, err := s.taskRepo.ListByDateRange(ctx, teamID, gridStart, gridEnd, status, carryOverToday)
	if err != nil {
		return nil, err
	}

	days := make([]CalendarDayDTO, 0, 42)
	for cur := gridStart; !cur.After(gridEnd); cur = cur.AddDate(0, 0, 1) {
		dateKey := cur.Format("2006-01-02")

		dayTasks := make([]model.Task, 0)
		for i := range tasks {
			if taskAppearsOnCalendarDay(tasks[i], dateKey, todayStr, s.loc) {
				dayTasks = append(dayTasks, tasks[i])
			}
		}

		// 排序：重要程度高优先 > 与我相关优先 > 开始日期早优先 > 创建时间早优先
		sort.SliceStable(dayTasks, func(i, j int) bool {
			if dayTasks[i].Priority != dayTasks[j].Priority {
				return dayTasks[i].Priority > dayTasks[j].Priority
			}
			iMine := assigneeMatches(dayTasks[i].AssigneeID, currentUserID)
			jMine := assigneeMatches(dayTasks[j].AssigneeID, currentUserID)
			if iMine != jMine {
				return iMine
			}
			di := dayTasks[i].TaskDate.Format("2006-01-02")
			dj := dayTasks[j].TaskDate.Format("2006-01-02")
			if di != dj {
				return di < dj
			}
			return dayTasks[i].CreatedAt.Before(dayTasks[j].CreatedAt)
		})

		total := len(dayTasks)
		limit := total
		if limit > previewLimit {
			limit = previewLimit
		}

		visible := make([]CalendarMiniTaskDTO, 0, limit)
		for k := 0; k < limit; k++ {
			t := dayTasks[k]
			isUnassigned := !t.IsActivity && t.AssigneeID == nil
			assigneeName := "未指定"
			shortPrefix := "待·"
			if t.IsActivity {
				assigneeName = "活动日"
				shortPrefix = "活·"
			} else if !isUnassigned && t.Assignee != nil {
				assigneeName = t.Assignee.Name
				shortPrefix = t.Assignee.ShortName() + "·"
			}
			isOverdue := t.Status == model.TaskStatusTodo && t.EffectiveEndDate().Format("2006-01-02") < todayStr
			visible = append(visible, CalendarMiniTaskDTO{
				ID:           t.ID,
				Title:        shortPrefix + firstLine(t.Content),
				Priority:     model.PriorityToCode(t.Priority),
				AssigneeName: assigneeName,
				IsActivity:   t.IsActivity,
				IsUnassigned: isUnassigned,
				IsMine:       assigneeMatches(t.AssigneeID, currentUserID),
				IsDispatched: t.IsDispatched,
				IsOverdue:    isOverdue,
			})
		}

		overflow := 0
		if total > limit {
			overflow = total - limit
		}

		days = append(days, CalendarDayDTO{
			Date:           dateKey,
			Day:            cur.Day(),
			IsCurrentMonth: cur.Month() == firstOfMonth.Month(),
			IsToday:        dateKey == todayStr,
			TotalCount:     total,
			OverflowCount:  overflow,
			VisibleTasks:   visible,
		})
	}

	return &CalendarResponse{
		Month:     firstOfMonth.Format("2006-01"),
		Status:    status,
		StartDate: gridStartStr,
		EndDate:   gridEndStr,
		Days:      days,
	}, nil
}

// rollingYearMonths 返回从 today 所在当月开始、连续 12 个月（当月 + 后续 11 个月）的月初日期列表。
func rollingYearMonths(today time.Time, loc *time.Location) []time.Time {
	base := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	months := make([]time.Time, 12)
	for i := 0; i < 12; i++ {
		months[i] = base.AddDate(0, i, 0)
	}
	return months
}

// GetYearSummary 返回从当月开始连续 12 个月（当月 + 后续 11 个月，不显示已过完的历史月份）列表，
// 仅包含「当前成员自己的任务 + 全员可见的活动日」。
func (s *TaskService) GetYearSummary(
	ctx context.Context,
	teamID, currentUserID uint64,
	_ int,
	status string,
) (*YearCalendarResponse, error) {
	today := s.todayDate()

	if status == "" {
		status = model.TaskStatusTodo
	}
	if status != model.TaskStatusTodo && status != model.TaskStatusDone && status != "all" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "状态参数仅支持 todo、done 或 all")
	}

	monthStarts := rollingYearMonths(today, s.loc)
	rangeStart := monthStarts[0]
	rangeEnd := monthStarts[len(monthStarts)-1].AddDate(0, 1, -1)

	queryStatus := status
	if queryStatus == "all" {
		queryStatus = ""
	}
	tasks, err := s.taskRepo.ListYearMineAndActivity(ctx, teamID, currentUserID, rangeStart, rangeEnd, queryStatus)
	if err != nil {
		return nil, err
	}

	currentMonthKey := today.Format("2006-01")
	months := make([]YearMonthGroupDTO, 0, len(monthStarts))

	for idxMonth, mStart := range monthStarts {
		mEnd := mStart.AddDate(0, 1, -1)
		mStartStr := mStart.Format("2006-01-02")
		mEndStr := mEnd.Format("2006-01-02")
		mKey := mStart.Format("2006-01")

		monthTasks := make([]model.Task, 0)
		for i := range tasks {
			tStart := tasks[i].TaskDate.Format("2006-01-02")
			tEnd := tasks[i].EffectiveEndDate().Format("2006-01-02")
			if tStart <= mEndStr && tEnd >= mStartStr {
				monthTasks = append(monthTasks, tasks[i])
			}
		}

		sort.SliceStable(monthTasks, func(i, j int) bool {
			di := monthTasks[i].TaskDate.Format("2006-01-02")
			dj := monthTasks[j].TaskDate.Format("2006-01-02")
			if di != dj {
				return di < dj
			}
			if monthTasks[i].IsActivity != monthTasks[j].IsActivity {
				return monthTasks[i].IsActivity
			}
			if monthTasks[i].Priority != monthTasks[j].Priority {
				return monthTasks[i].Priority > monthTasks[j].Priority
			}
			return monthTasks[i].CreatedAt.Before(monthTasks[j].CreatedAt)
		})

		items := make([]YearTaskItemDTO, 0, len(monthTasks))
		for idx, t := range monthTasks {
			endDate := t.EffectiveEndDate()
			items = append(items, YearTaskItemDTO{
				ID:                 t.ID,
				Seq:                idx + 1,
				Content:            firstLine(t.Content),
				Priority:           model.PriorityToCode(t.Priority),
				PriorityShortLabel: priorityShortLabel(t.Priority),
				IsActivity:         t.IsActivity,
				IsMine:             assigneeMatches(t.AssigneeID, currentUserID),
				TaskDate:           t.TaskDate.Format("2006-01-02"),
				EndDate:            endDate.Format("2006-01-02"),
				ShortDateLabel:     formatShortChineseDateRange(t.TaskDate, endDate),
				Status:             t.Status,
			})
		}

		showYear := idxMonth == 0 || mStart.Month() == time.January
		months = append(months, YearMonthGroupDTO{
			Year:           mStart.Year(),
			YearLabel:      fmt.Sprintf("%d年", mStart.Year()),
			ShowYear:       showYear,
			Month:          int(mStart.Month()),
			MonthKey:       mKey,
			MonthLabel:     fmt.Sprintf("%d月", int(mStart.Month())),
			IsCurrentMonth: mKey == currentMonthKey,
			ItemCount:      len(items),
			Items:          items,
		})
	}

	firstMonth := monthStarts[0]
	lastMonth := monthStarts[len(monthStarts)-1]
	rangeLabel := fmt.Sprintf("%s - %s", firstMonth.Format("2006.01"), lastMonth.Format("2006.01"))

	return &YearCalendarResponse{
		Year:       today.Year(),
		RangeLabel: rangeLabel,
		Status:     status,
		Months:     months,
	}, nil
}

// CreateActivity 发布全员可见的「活动日」事项（支持日期区间与重要程度）。
func (s *TaskService) CreateActivity(ctx context.Context, teamID, userID uint64, req CreateActivityRequest) (*TaskDetailDTO, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "活动日内容不能为空且不超过 500 字")
	}

	startDate, endDate, err := s.parseDateRange(req.TaskDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	priority, ok := model.ParsePriority(req.Priority)
	if !ok {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "重要程度仅支持 high / medium / low")
	}

	task := &model.Task{
		TeamID:        teamID,
		CreatorID:     userID,
		AssigneeID:    nil,
		TaskDate:      startDate,
		EndDate:       &endDate,
		Content:       content,
		Priority:      priority,
		IsActivity:    true,
		IsDispatched:  false,
		ConfirmStatus: model.ConfirmStatusNone,
		Status:        model.TaskStatusTodo,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	loaded, err := s.taskRepo.FindByIDAndTeam(ctx, task.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toTaskDetailDTO(loaded, userID)
	return &dto, nil
}

// GetDayTasks 获取某一天团队所有成员的事务列表（支持状态与成员筛选）。
// 当查询日期为「今天」时，自动包含所有截至今天仍未完成的任务（即使其结束日期已过）。
func (s *TaskService) GetDayTasks(
	ctx context.Context,
	teamID, currentUserID uint64,
	dateStr, status string,
	memberID *uint64,
) (*DayTasksResponse, error) {
	targetDate, err := s.parseDateOrToday(dateStr)
	if err != nil {
		return nil, err
	}

	targetDateStr := targetDate.Format("2006-01-02")
	todayStr := s.todayDate().Format("2006-01-02")
	isToday := targetDateStr == todayStr

	allDayTasks, err := s.taskRepo.ListByDate(ctx, teamID, targetDate, isToday, "", nil)
	if err != nil {
		return nil, err
	}

	summary := DayTaskSummary{}
	items := make([]TaskDetailDTO, 0, len(allDayTasks))

	for i := range allDayTasks {
		t := &allDayTasks[i]
		if !taskAppearsOnCalendarDay(*t, targetDateStr, todayStr, s.loc) {
			continue
		}

		summary.Total++
		if t.Status == model.TaskStatusDone {
			summary.Done++
		} else {
			summary.Todo++
		}

		if (status == model.TaskStatusTodo || status == model.TaskStatusDone) && t.Status != status {
			continue
		}
		if memberID != nil && *memberID > 0 && !assigneeMatches(t.AssigneeID, *memberID) {
			continue
		}

		items = append(items, s.toTaskDetailDTO(t, currentUserID))
	}

	return &DayTasksResponse{
		Date:    targetDate.Format("2006-01-02"),
		Summary: summary,
		Items:   items,
	}, nil
}

// ListHallTasks 获取任务大堂列表：
// - scope=todo（默认，兼容空值与 all）：全部未完成任务，且「未指定」任务严格排在最前面
// - scope=unassigned：仅「未指定」待抢任务（未完成）
// - scope=done：全部已完成任务（按完成时间倒序）
// - scope=mine：仅当前成员自己的未完成任务（待确认排在前）
func (s *TaskService) ListHallTasks(ctx context.Context, teamID, currentUserID uint64, scope, dateStr string) (*HallTasksResponse, error) {
	normalizedScope := strings.TrimSpace(scope)
	if normalizedScope == "" || normalizedScope == "all" {
		normalizedScope = "todo"
	}
	if normalizedScope != "todo" && normalizedScope != "unassigned" && normalizedScope != "done" && normalizedScope != "mine" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "scope 参数仅支持 todo、unassigned、done 或 mine")
	}

	var targetDate *time.Time
	if strings.TrimSpace(dateStr) != "" {
		parsed, err := s.parseDateOrToday(dateStr)
		if err != nil {
			return nil, err
		}
		targetDate = &parsed
	}

	allTasks, err := s.taskRepo.ListHallTasks(ctx, teamID, targetDate)
	if err != nil {
		return nil, err
	}

	todoCount := 0
	unassignedCount := 0
	doneCount := 0
	mineCount := 0
	filtered := make([]model.Task, 0, len(allTasks))

	for i := range allTasks {
		t := allTasks[i]
		isDone := t.Status == model.TaskStatusDone
		isUnassigned := t.AssigneeID == nil
		isMine := assigneeMatches(t.AssigneeID, currentUserID)

		if isDone {
			doneCount++
			if normalizedScope == "done" {
				filtered = append(filtered, t)
			}
			continue
		}

		todoCount++
		if isUnassigned {
			unassignedCount++
		}
		if isMine {
			mineCount++
		}

		switch normalizedScope {
		case "todo":
			filtered = append(filtered, t)
		case "unassigned":
			if isUnassigned {
				filtered = append(filtered, t)
			}
		case "mine":
			if isMine {
				filtered = append(filtered, t)
			}
		}
	}

	sortHallTasks(filtered, normalizedScope, currentUserID)

	items := make([]TaskDetailDTO, 0, len(filtered))
	for i := range filtered {
		items = append(items, s.toTaskDetailDTO(&filtered[i], currentUserID))
	}

	return &HallTasksResponse{
		Scope:           normalizedScope,
		Total:           len(items),
		TodoCount:       todoCount,
		UnassignedCount: unassignedCount,
		DoneCount:       doneCount,
		MineCount:       mineCount,
		Items:           items,
	}, nil
}

func sortHallTasks(tasks []model.Task, scope string, currentUserID uint64) {
	if scope == "done" {
		sort.SliceStable(tasks, func(i, j int) bool {
			ti := tasks[i].UpdatedAt
			if tasks[i].CompletedAt != nil {
				ti = *tasks[i].CompletedAt
			}
			tj := tasks[j].UpdatedAt
			if tasks[j].CompletedAt != nil {
				tj = *tasks[j].CompletedAt
			}
			if !ti.Equal(tj) {
				return ti.After(tj)
			}
			return tasks[i].TaskDate.After(tasks[j].TaskDate)
		})
		return
	}

	sort.SliceStable(tasks, func(i, j int) bool {
		// 「未完成」视图下，未指定任务始终排在最前面
		iUnassigned := tasks[i].AssigneeID == nil
		jUnassigned := tasks[j].AssigneeID == nil
		if iUnassigned != jUnassigned {
			return iUnassigned
		}

		// 「我的任务」视图下，待我确认的派遣任务优先靠前
		if scope == "mine" {
			iPending := tasks[i].IsDispatched && assigneeMatches(tasks[i].AssigneeID, currentUserID) && tasks[i].ConfirmStatus == model.ConfirmStatusPending
			jPending := tasks[j].IsDispatched && assigneeMatches(tasks[j].AssigneeID, currentUserID) && tasks[j].ConfirmStatus == model.ConfirmStatusPending
			if iPending != jPending {
				return iPending
			}
		}

		di := tasks[i].TaskDate.Format("2006-01-02")
		dj := tasks[j].TaskDate.Format("2006-01-02")
		if di != dj {
			return di < dj
		}
		if tasks[i].Priority != tasks[j].Priority {
			return tasks[i].Priority > tasks[j].Priority
		}
		return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
	})
}

// ClaimTask 团队成员抢任务（原子操作：成功后该任务自动隶属于该成员并标记已确认）。
func (s *TaskService) ClaimTask(ctx context.Context, teamID, userID, taskID uint64) (*TaskDetailDTO, error) {
	now := time.Now().In(s.loc)
	claimed, err := s.taskRepo.ClaimTask(ctx, taskID, teamID, userID, now)
	if err != nil {
		return nil, err
	}

	if !claimed {
		existing, findErr := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
		if findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				return nil, ErrNotFound
			}
			return nil, findErr
		}
		if existing.AssigneeID != nil {
			return nil, NewAppError(http.StatusConflict, "TASK_ALREADY_CLAIMED", "手慢了一步，该任务已被其他成员领取")
		}
		return nil, NewAppError(http.StatusBadRequest, "TASK_NOT_CLAIMABLE", "当前任务状态不可领取")
	}

	loaded, err := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toTaskDetailDTO(loaded, userID)
	return &dto, nil
}

// CreateTask 自主新增团队共享事务（支持单日或日期区间）。
func (s *TaskService) CreateTask(ctx context.Context, teamID, userID uint64, req CreateTaskRequest) (*TaskDetailDTO, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "事务内容不能为空且不超过 500 字")
	}

	startDate, endDate, err := s.parseDateRange(req.TaskDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	priority, ok := model.ParsePriority(req.Priority)
	if !ok {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "重要程度仅支持 high / medium / low")
	}

	assigneeID := userID
	task := &model.Task{
		TeamID:        teamID,
		CreatorID:     userID,
		AssigneeID:    &assigneeID,
		TaskDate:      startDate,
		EndDate:       &endDate,
		Content:       content,
		Priority:      priority,
		IsDispatched:  false,
		ConfirmStatus: model.ConfirmStatusNone,
		Status:        model.TaskStatusTodo,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	loaded, err := s.taskRepo.FindByIDAndTeam(ctx, task.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toTaskDetailDTO(loaded, userID)
	return &dto, nil
}

// DispatchTask 发布任务：支持日期区间（task_date ~ end_date），支持指定成员（派遣并发送微信通知）或「未指定」（进入任务大堂供全员抢单）。
func (s *TaskService) DispatchTask(ctx context.Context, teamID, dispatcherID uint64, req DispatchTaskRequest) (*TaskDetailDTO, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "任务内容不能为空且不超过 500 字")
	}

	startDate, endDate, err := s.parseDateRange(req.TaskDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	priority, ok := model.ParsePriority(req.Priority)
	if !ok {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "重要程度仅支持 high / medium / low")
	}

	var assignee *model.User
	var assigneeIDPtr *uint64
	confirmStatus := model.ConfirmStatusNone

	if req.AssigneeID != nil && *req.AssigneeID > 0 {
		found, err := s.userRepo.FindByIDAndTeam(ctx, *req.AssigneeID, teamID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, NewAppError(http.StatusNotFound, "ASSIGNEE_NOT_FOUND", "所选接收成员不存在或不属于当前团队")
			}
			return nil, err
		}
		if found.Status != model.UserStatusActive {
			return nil, NewAppError(http.StatusBadRequest, "ASSIGNEE_DISABLED", "所选接收成员已被停用")
		}
		assignee = found
		idVal := found.ID
		assigneeIDPtr = &idVal
		confirmStatus = model.ConfirmStatusPending
	}

	task := &model.Task{
		TeamID:        teamID,
		CreatorID:     dispatcherID,
		AssigneeID:    assigneeIDPtr,
		TaskDate:      startDate,
		EndDate:       &endDate,
		Content:       content,
		Priority:      priority,
		IsDispatched:  true,
		ConfirmStatus: confirmStatus,
		Status:        model.TaskStatusTodo,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	loaded, err := s.taskRepo.FindByIDAndTeam(ctx, task.ID, teamID)
	if err != nil {
		return nil, err
	}

	// 若指定了具体接收成员，异步下发微信订阅通知，并根据发送结果扣减/同步剩余提醒额度
	if assignee != nil && s.wxClient != nil {
		if assignee.WxOpenID == nil || *assignee.WxOpenID == "" {
			log.Printf("[dispatch] skip wechat notify: task=%d assignee=%d (%s) has empty wx_openid", loaded.ID, assignee.ID, assignee.Name)
		} else {
			dispatcherName := "团队成员"
			if loaded.Creator != nil && loaded.Creator.Name != "" {
				dispatcherName = loaded.Creator.Name
			}
			createdAtLocal := loaded.CreatedAt.In(s.loc)
			dueDate := loaded.EffectiveEndDate()
			remark := fmt.Sprintf("由%s发起 · %s", dispatcherName, model.PriorityToLabel(loaded.Priority))
			payload := DispatchNotifyPayload{
				OpenID:       *assignee.WxOpenID,
				Content:      loaded.Content,
				Remark:       remark,
				CreatedTime:  createdAtLocal.Format("2006年01月02日 15:04"),
				DueTime:      dueDate.Format("2006年01月02日") + " 23:59",
				AssigneeName: assignee.Name,
				PagePath:     fmt.Sprintf("pages/task-day/task-day?date=%s", loaded.TaskDate.Format("2006-01-02")),
			}
			assigneeIDVal := assignee.ID
			taskIDVal := loaded.ID
			go func() {
				notifyCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				sent, err := s.wxClient.SendDispatchNotification(notifyCtx, payload)
				if err != nil {
					log.Printf("[dispatch] send wechat notify failed for task=%d assignee=%d: %v", taskIDVal, assigneeIDVal, err)
					var wxErr *WeChatAPIError
					if errors.As(err, &wxErr) && wxErr.IsQuotaExhausted() {
						if resetErr := s.userRepo.ResetSubscribeQuota(notifyCtx, assigneeIDVal); resetErr != nil {
							log.Printf("[dispatch] reset subscribe quota failed for user=%d: %v", assigneeIDVal, resetErr)
						}
					}
					return
				}
				if sent {
					remaining, decErr := s.userRepo.IncrementSubscribeQuota(notifyCtx, assigneeIDVal, -1)
					if decErr != nil {
						log.Printf("[dispatch] decrement subscribe quota failed for user=%d: %v", assigneeIDVal, decErr)
					} else {
						log.Printf("[dispatch] sent wechat notify ok: task=%d assignee=%d remaining_quota=%d", taskIDVal, assigneeIDVal, remaining)
					}
				}
			}()
		}
	}

	dto := s.toTaskDetailDTO(loaded, dispatcherID)
	return &dto, nil
}

// ConfirmTask 被派遣人点击「收到」，标记该事务为「已确认」。
func (s *TaskService) ConfirmTask(ctx context.Context, teamID, userID, taskID uint64) (*TaskDetailDTO, error) {
	task, err := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if !task.IsDispatched || task.AssigneeID == nil {
		return nil, NewAppError(http.StatusBadRequest, "NOT_DISPATCHED", "仅定向派遣事务需要确认收到")
	}
	if !assigneeMatches(task.AssigneeID, userID) {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "仅被派遣成员本人可点击收到")
	}

	if task.ConfirmStatus != model.ConfirmStatusConfirmed {
		now := time.Now().In(s.loc)
		task.ConfirmStatus = model.ConfirmStatusConfirmed
		task.ConfirmedAt = &now
		if err := s.taskRepo.Update(ctx, task); err != nil {
			return nil, err
		}
	}

	dto := s.toTaskDetailDTO(task, userID)
	return &dto, nil
}

// UpdateTaskStatus 切换事务完成状态（todo <-> done）。
func (s *TaskService) UpdateTaskStatus(ctx context.Context, teamID, userID, taskID uint64, status string) (*TaskDetailDTO, error) {
	if status != model.TaskStatusTodo && status != model.TaskStatusDone {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "状态仅支持 todo 或 done")
	}

	task, err := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if task.CreatorID != userID && !assigneeMatches(task.AssigneeID, userID) {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "仅创建人或执行人可修改完成状态")
	}

	task.Status = status
	if status == model.TaskStatusDone {
		now := time.Now().In(s.loc)
		task.CompletedAt = &now
	} else {
		task.CompletedAt = nil
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	dto := s.toTaskDetailDTO(task, userID)
	return &dto, nil
}

// UpdateTask 编辑事务日期区间、内容与重要程度。
func (s *TaskService) UpdateTask(ctx context.Context, teamID, userID, taskID uint64, req UpdateTaskRequest) (*TaskDetailDTO, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "事务内容不能为空且不超过 500 字")
	}

	task, err := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if task.CreatorID != userID && !assigneeMatches(task.AssigneeID, userID) {
		return nil, ErrForbidden
	}

	startStr := strings.TrimSpace(req.TaskDate)
	endStr := strings.TrimSpace(req.EndDate)
	if startStr != "" || endStr != "" {
		if startStr == "" {
			startStr = task.TaskDate.Format("2006-01-02")
		}
		if endStr == "" {
			endStr = startStr
		}
		startDate, endDate, err := s.parseDateRange(startStr, endStr)
		if err != nil {
			return nil, err
		}
		task.TaskDate = startDate
		task.EndDate = &endDate
	}

	if strings.TrimSpace(req.Priority) != "" {
		priority, ok := model.ParsePriority(req.Priority)
		if !ok {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "重要程度仅支持 high / medium / low")
		}
		task.Priority = priority
	}

	task.Content = content
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	dto := s.toTaskDetailDTO(task, userID)
	return &dto, nil
}

// DeleteTask 删除事务（软删除）。
func (s *TaskService) DeleteTask(ctx context.Context, teamID, userID, taskID uint64) error {
	task, err := s.taskRepo.FindByIDAndTeam(ctx, taskID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if task.CreatorID != userID && !assigneeMatches(task.AssigneeID, userID) {
		return ErrForbidden
	}
	return s.taskRepo.Delete(ctx, taskID, teamID)
}

func (s *TaskService) parseDateOrToday(dateStr string) (time.Time, error) {
	trimmed := strings.TrimSpace(dateStr)
	if trimmed == "" {
		return s.todayDate(), nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", trimmed, s.loc)
	if err != nil {
		return time.Time{}, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "日期格式需为 YYYY-MM-DD，例如 2026-12-08")
	}
	return parsed, nil
}

func (s *TaskService) parseDateRange(startStr, endStr string) (time.Time, time.Time, error) {
	startDate, err := s.parseDateOrToday(startStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if strings.TrimSpace(endStr) == "" {
		return startDate, startDate, nil
	}
	endDate, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(endStr), s.loc)
	if err != nil {
		return time.Time{}, time.Time{}, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "结束日期格式需为 YYYY-MM-DD")
	}
	if endDate.Format("2006-01-02") < startDate.Format("2006-01-02") {
		return time.Time{}, time.Time{}, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "结束日期不能早于开始日期")
	}
	return startDate, endDate, nil
}

func (s *TaskService) toTaskDetailDTO(t *model.Task, currentUserID uint64) TaskDetailDTO {
	creatorName := ""
	if t.Creator != nil {
		creatorName = t.Creator.Name
	}

	isUnassigned := !t.IsActivity && t.AssigneeID == nil
	var assigneeID uint64
	assigneeName := "未指定"
	assigneeShort := "待"
	if t.IsActivity {
		assigneeName = "全员活动日"
		assigneeShort = "活"
	} else if !isUnassigned {
		assigneeID = *t.AssigneeID
		if t.Assignee != nil {
			assigneeName = t.Assignee.Name
			assigneeShort = t.Assignee.ShortName()
		}
	}

	startStr := t.TaskDate.Format("2006-01-02")
	endStr := t.EffectiveEndDate().Format("2006-01-02")
	rangeLabel := startStr
	if endStr > startStr {
		rangeLabel = startStr + " ~ " + endStr
	}

	todayStr := s.todayDate().Format("2006-01-02")
	isOverdue := t.Status == model.TaskStatusTodo && endStr < todayStr

	confirmedAt := ""
	if t.ConfirmedAt != nil {
		confirmedAt = t.ConfirmedAt.In(s.loc).Format("15:04") + " 已确认"
	}
	completedAt := ""
	if t.CompletedAt != nil {
		completedAt = t.CompletedAt.In(s.loc).Format("2006-01-02 15:04")
	}

	dispatcherName := ""
	if t.IsDispatched {
		dispatcherName = creatorName
	}

	return TaskDetailDTO{
		ID:             t.ID,
		TaskDate:       startStr,
		EndDate:        endStr,
		DateRangeLabel: rangeLabel,
		IsOverdue:      isOverdue,
		Content:        t.Content,
		Priority:       model.PriorityToCode(t.Priority),
		PriorityLabel:  model.PriorityToLabel(t.Priority),
		CreatorID:      t.CreatorID,
		CreatorName:    creatorName,
		AssigneeID:     assigneeID,
		AssigneeName:   assigneeName,
		AssigneeShort:  assigneeShort,
		IsActivity:     t.IsActivity,
		IsUnassigned:   isUnassigned,
		IsMine:         assigneeMatches(t.AssigneeID, currentUserID),
		IsDispatched:   t.IsDispatched,
		DispatcherName: dispatcherName,
		ConfirmStatus:  t.ConfirmStatus,
		ConfirmedAt:    confirmedAt,
		Status:         t.Status,
		CompletedAt:    completedAt,
		CreatedAt:      t.CreatedAt.In(s.loc).Format("15:04"),
	}
}

func mondayCalendarRange(firstOfMonth time.Time) (time.Time, time.Time) {
	startOffset := (int(firstOfMonth.Weekday()) + 6) % 7
	gridStart := firstOfMonth.AddDate(0, 0, -startOffset)

	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
	endWeekdayMon := (int(lastOfMonth.Weekday()) + 6) % 7
	endOffset := 6 - endWeekdayMon
	gridEnd := lastOfMonth.AddDate(0, 0, endOffset)

	return gridStart, gridEnd
}

func firstLine(s string) string {
	trimmed := strings.TrimSpace(s)
	if idx := strings.IndexAny(trimmed, "\r\n"); idx >= 0 {
		return strings.TrimSpace(trimmed[:idx])
	}
	return trimmed
}

func priorityShortLabel(p int16) string {
	switch p {
	case model.TaskPriorityHigh:
		return "紧急"
	case model.TaskPriorityLow:
		return "普通"
	default:
		return "重要"
	}
}

func formatShortChineseDateRange(start, end time.Time) string {
	sStr := start.Format("2006-01-02")
	eStr := end.Format("2006-01-02")
	sm, sd := int(start.Month()), start.Day()
	if eStr <= sStr {
		return fmt.Sprintf("%d月%d日", sm, sd)
	}
	em, ed := int(end.Month()), end.Day()
	if sm == em && start.Year() == end.Year() {
		return fmt.Sprintf("%d月%d-%d日", sm, sd, ed)
	}
	return fmt.Sprintf("%d月%d日-%d月%d日", sm, sd, em, ed)
}
