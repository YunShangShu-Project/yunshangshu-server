package handler

import (
	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type ExpenseHandler struct {
	expenseSvc *service.ExpenseService
}

func NewExpenseHandler(expenseSvc *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{expenseSvc: expenseSvc}
}

func (h *ExpenseHandler) ListMonthly(c *gin.Context) {
	month := c.Query("month")
	category := c.Query("category")
	spenderID, ok := parseOptionalUintQuery(c, "spender_id")
	if !ok {
		return
	}

	resp, err := h.expenseSvc.GetMonthlyExpenses(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		month,
		category,
		spenderID,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *ExpenseHandler) Detail(c *gin.Context) {
	expenseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	resp, err := h.expenseSvc.GetExpenseDetail(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		expenseID,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *ExpenseHandler) Create(c *gin.Context) {
	var req service.CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写完整的消费分类、金额和事由")
		return
	}

	resp, err := h.expenseSvc.CreateExpense(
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

func (h *ExpenseHandler) Update(c *gin.Context) {
	expenseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req service.UpdateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写完整的消费分类、金额和事由")
		return
	}

	resp, err := h.expenseSvc.UpdateExpense(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		expenseID,
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *ExpenseHandler) Delete(c *gin.Context) {
	expenseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.expenseSvc.DeleteExpense(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		expenseID,
	); err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
