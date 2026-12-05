package handler

import (
	"github.com/gin-gonic/gin"

	"yunshanghua/internal/middleware"
	"yunshanghua/internal/service"
)

type InventoryHandler struct {
	inventorySvc *service.InventoryService
}

func NewInventoryHandler(inventorySvc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventorySvc: inventorySvc}
}

func (h *InventoryHandler) List(c *gin.Context) {
	category := c.Query("category")
	keyword := c.Query("keyword")

	resp, err := h.inventorySvc.List(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		category,
		keyword,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *InventoryHandler) Create(c *gin.Context) {
	var req service.CreateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写库存物品名称")
		return
	}

	resp, err := h.inventorySvc.Create(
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

func (h *InventoryHandler) Update(c *gin.Context) {
	itemID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req service.UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请填写库存物品名称")
		return
	}

	resp, err := h.inventorySvc.Update(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		itemID,
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *InventoryHandler) UpdateQuantity(c *gin.Context) {
	itemID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req service.UpdateInventoryQuantityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "请提供有效的数量参数")
		return
	}

	resp, err := h.inventorySvc.UpdateQuantity(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		middleware.CurrentUserID(c),
		itemID,
		req,
	)
	if err != nil {
		HandleError(c, err)
		return
	}
	OK(c, resp)
}

func (h *InventoryHandler) Delete(c *gin.Context) {
	itemID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := h.inventorySvc.Delete(
		c.Request.Context(),
		middleware.CurrentTeamID(c),
		itemID,
	); err != nil {
		HandleError(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
