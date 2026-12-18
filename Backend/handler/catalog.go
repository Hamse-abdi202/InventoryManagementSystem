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

type CatalogHandler struct {
	catalogService *service.CatalogService
}

func RegisterCatalogHandler() *CatalogHandler {
	repo := repository.RegisterCatalogRepo(infra.DB)
	return &CatalogHandler{
		catalogService: service.RegisterCatalogService(repo)}
}

func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

func (h *CatalogHandler) CreateCategory(c *gin.Context) {
	var data dtos.CategoryDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.CreateCategory(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Category created successfully", nil)
}
func (h *CatalogHandler) ListCategories(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.catalogService.ListCategories(c.Query("search"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{
		"items": items, "total": total, 
		"page": page,
		 "limit": limit,
		})
}
func (h *CatalogHandler) GetCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.catalogService.GetCategory(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *CatalogHandler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.CategoryDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.UpdateCategory(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Category updated successfully", nil)
}
func (h *CatalogHandler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.catalogService.DeleteCategory(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Category deleted successfully", nil)
}

func (h *CatalogHandler) CreateBrand(c *gin.Context) {
	var data dtos.BrandDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.CreateBrand(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Brand created successfully", nil)
}
func (h *CatalogHandler) ListBrands(c *gin.Context) {
	page, limit := pagination(c)
	items, total, status, err := h.catalogService.ListBrands(c.Query("search"), page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *CatalogHandler) GetBrand(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.catalogService.GetBrand(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *CatalogHandler) UpdateBrand(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.BrandDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.UpdateBrand(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Brand updated successfully", nil)
}
func (h *CatalogHandler) DeleteBrand(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.catalogService.DeleteBrand(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Brand deleted successfully", nil)
}

func (h *CatalogHandler) CreateProduct(c *gin.Context) {
	var data dtos.ProductDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.CreateProduct(data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Product created successfully", nil)
}
func (h *CatalogHandler) ListProducts(c *gin.Context) {
	page, limit := pagination(c)
	var categoryID, brandID *uint
	if value, err := strconv.ParseUint(c.Query("categoryId"), 10, 32); err == nil {
		id := uint(value)
		categoryID = &id
	}
	if value, err := strconv.ParseUint(c.Query("brandId"), 10, 32); err == nil {
		id := uint(value)
		brandID = &id
	}
	items, total, status, err := h.catalogService.ListProducts(c.Query("search"), categoryID, brandID, page, limit)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h *CatalogHandler) GetProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, status, err := h.catalogService.GetProduct(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "success", item)
}
func (h *CatalogHandler) UpdateProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var data dtos.ProductDto
	if err := c.ShouldBindJSON(&data); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.catalogService.UpdateProduct(uint(id), data)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Product updated successfully", nil)
}
func (h *CatalogHandler) DeleteProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	status, err := h.catalogService.DeleteProduct(uint(id))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Product deleted successfully", nil)
}
