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

type TransactionHandler struct{ transactionService *service.TransactionService }

func RegisterTransactionHandler() *TransactionHandler {
	repo := repository.RegisterTransactionRepo(infra.DB)
	return &TransactionHandler{transactionService: service.RegisterTransactionService(repo)}
}

func (h *TransactionHandler) CreatePurchase(c *gin.Context) {
	var data dtos.PurchaseOrderDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.transactionService.CreatePurchase(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Purchase order created successfully", nil)
}
func (h *TransactionHandler) ReceivePurchase(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.PurchaseReceiptDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.transactionService.ReceivePurchase(uint(id), data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Purchase goods received successfully", nil)
}
func (h *TransactionHandler) CancelPurchase(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.transactionService.CancelPurchase(uint(id), responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Purchase cancelled successfully", nil)
}
func (h *TransactionHandler) ListPurchases(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.transactionService.ListPurchases(c.Query("status"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *TransactionHandler) GetPurchase(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.transactionService.GetPurchase(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *TransactionHandler) CreateSale(c *gin.Context) {
	var data dtos.SalesOrderDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.transactionService.CreateSale(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Sales order created successfully", nil)
}
func (h *TransactionHandler) FulfillSale(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.SalesFulfillmentDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.transactionService.FulfillSale(uint(id), data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Sales order fulfilled successfully", nil)
}
func (h *TransactionHandler) CancelSale(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.transactionService.CancelSale(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Sales order cancelled successfully", nil)
}
func (h *TransactionHandler) ListSales(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.transactionService.ListSales(c.Query("status"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *TransactionHandler) GetSale(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.transactionService.GetSale(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *TransactionHandler) RecordPayment(c *gin.Context) {
	var data dtos.PaymentDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.transactionService.RecordPayment(data, responsibleID(c))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Payment recorded successfully", nil)
}
