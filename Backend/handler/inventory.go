package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/helpers"
	"github.com/invon/inventory/infra"
	"github.com/invon/inventory/repository"
	"github.com/invon/inventory/service"
)

type InventoryHandler struct {
	inventoryService *service.InventoryService
}

func RegisterInventoryHandler() *InventoryHandler {
	repo := repository.RegisterInventoryRepo(infra.DB)
	return &InventoryHandler{inventoryService: service.RegisterInventoryService(repo)}
}

func responsibleID(c *gin.Context) uint {
	value, exists := c.Get("userId")
	if !exists {
		return 0
	}
	switch id := value.(type) {
	case float64:
		return uint(id)
	case uint:
		return id
	default:
		return 0
	}
}

func (h *InventoryHandler) CreateWarehouse(c *gin.Context) {
	var data dtos.WarehouseDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.CreateWarehouse(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Warehouse created successfully", nil)
}
func (h *InventoryHandler) ListWarehouses(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.inventoryService.ListWarehouses(c.Query("search"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *InventoryHandler) GetWarehouse(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.inventoryService.GetWarehouse(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *InventoryHandler) UpdateWarehouse(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.WarehouseDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.UpdateWarehouse(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Warehouse updated successfully", nil)
}
func (h *InventoryHandler) DeleteWarehouse(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.inventoryService.DeleteWarehouse(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Warehouse deleted successfully", nil)
}
func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	var data dtos.StockAdjustmentDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.AdjustStock(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Stock adjusted successfully", nil)
}
func (h *InventoryHandler) StockIn(c *gin.Context) {
	var data dtos.StockMoveDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.StockIn(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Stock received successfully", nil)
}
func (h *InventoryHandler) StockOut(c *gin.Context) {
	var data dtos.StockMoveDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.StockOut(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Stock issued successfully", nil)
}
func (h *InventoryHandler) TransferStock(c *gin.Context) {
	var data dtos.StockTransferDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.inventoryService.Transfer(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Stock transfer completed successfully", nil)
}
func (h *InventoryHandler) ListMovements(c *gin.Context) {
	page, limit := pagination(c)
	var productID, warehouseID *uint
	if value, err := strconv.ParseUint(c.Query("productId"), 10, 32); err == nil {
		id := uint(value)
		productID = &id
	}
	if value, err := strconv.ParseUint(c.Query("warehouseId"), 10, 32); err == nil {
		id := uint(value)
		warehouseID = &id
	}
	items, total, status, err := h.inventoryService.ListMovements(productID, warehouseID, page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
