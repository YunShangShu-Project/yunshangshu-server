package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type TaskHandler struct {
	taskSvc *service.TaskService
}

func NewTaskHandler(taskSvc *service.TaskService) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc}
}

func (h *TaskHandler) GetCalendar(c *gin.Context) {
	month := c.Query("month")
	status := c.Query("status")
	previewLimit := 0
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			previewLimit = parsed
		}
	}

	resp, err := h.taskSvc.GetCalendar(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		month,
		status,
		previewLimit,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) GetYear(c *gin.Context) {
	year := 0
	if raw := c.Query("year"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			year = parsed
		}
	}
	status := c.Query("status")

	resp, err := h.taskSvc.GetYearSummary(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		year,
		status,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) CreateActivity(c *gin.Context) {
	var req service.CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写活动日内容")
		return
	}

	resp, err := h.taskSvc.CreateActivity(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	Created(c, resp)
}

func (h *TaskHandler) GetDayTasks(c *gin.Context) {
	date := c.Query("date")
	status := c.Query("status")
	memberID, ok := parseOptionalUintQuery(c, "member_id")
	if !ok {
		return
	}

	resp, err := h.taskSvc.GetDayTasks(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		date,
		status,
		memberID,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) ListHall(c *gin.Context) {
	scope := c.Query("scope")
	date := c.Query("date")
	resp, err := h.taskSvc.ListHallTasks(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		scope,
		date,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) Claim(c *gin.Context) {
	taskID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	resp, err := h.taskSvc.ClaimTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		taskID,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req service.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写事务内容")
		return
	}

	resp, err := h.taskSvc.CreateTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	Created(c, resp)
}

func (h *TaskHandler) Dispatch(c *gin.Context) {
	var req service.DispatchTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写任务内容")
		return
	}

	resp, err := h.taskSvc.DispatchTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	Created(c, resp)
}

func (h *TaskHandler) Confirm(c *gin.Context) {
	taskID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	resp, err := h.taskSvc.ConfirmTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		taskID,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	taskID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req service.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供目标状态 todo 或 done")
		return
	}

	resp, err := h.taskSvc.UpdateTaskStatus(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		taskID,
		req.Status,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) Update(c *gin.Context) {
	taskID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req service.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写事务内容")
		return
	}

	resp, err := h.taskSvc.UpdateTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		taskID,
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	taskID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.taskSvc.DeleteTask(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		taskID,
	); err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
