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

type PartnerHandler struct{ partnerService *service.PartnerService }

func RegisterPartnerHandler() *PartnerHandler {
	repo := repository.RegisterPartnerRepo(infra.DB)
	return &PartnerHandler{partnerService: service.RegisterPartnerService(repo)}
}

func (h *PartnerHandler) CreateSupplier(c *gin.Context) {
	var data dtos.SupplierDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.partnerService.CreateSupplier(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Supplier created successfully", nil)
}
func (h *PartnerHandler) ListSuppliers(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.partnerService.ListSuppliers(c.Query("search"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *PartnerHandler) GetSupplier(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.partnerService.GetSupplier(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *PartnerHandler) UpdateSupplier(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.SupplierDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.partnerService.UpdateSupplier(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Supplier updated successfully", nil)
}
func (h *PartnerHandler) DeleteSupplier(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.partnerService.DeleteSupplier(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Supplier deleted successfully", nil)
}
func (h *PartnerHandler) CreateCustomer(c *gin.Context) {
	var data dtos.CustomerDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.partnerService.CreateCustomer(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Customer created successfully", nil)
}
func (h *PartnerHandler) ListCustomers(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.partnerService.ListCustomers(c.Query("search"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *PartnerHandler) GetCustomer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.partnerService.GetCustomer(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *PartnerHandler) UpdateCustomer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.CustomerDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.partnerService.UpdateCustomer(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Customer updated successfully", nil)
}
func (h *PartnerHandler) DeleteCustomer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.partnerService.DeleteCustomer(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Customer deleted successfully", nil)
}
