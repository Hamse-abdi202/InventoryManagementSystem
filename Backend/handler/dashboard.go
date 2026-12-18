package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/invon/inventory/helpers"
	"github.com/invon/inventory/infra"
	"github.com/invon/inventory/models"
)

type DashboardHandler struct{}

func RegisterDashboardHandler() *DashboardHandler { return &DashboardHandler{} }

func (h *DashboardHandler) Summary(c *gin.Context) {
	db := infra.DB
	var productCount, categoryCount, warehouseCount, supplierCount, customerCount int64
	var inventoryQuantity, inventoryValue float64
	db.Model(&models.Product{}).Count(&productCount)
	db.Model(&models.Category{}).Count(&categoryCount)
	db.Model(&models.Warehouse{}).Count(&warehouseCount)
	db.Model(&models.Supplier{}).Count(&supplierCount)
	db.Model(&models.Customer{}).Count(&customerCount)
	db.Model(&models.WarehouseStock{}).Select("COALESCE(SUM(quantity),0)").Row().Scan(&inventoryQuantity)
	db.Table("warehouse_stocks ws").Joins("JOIN products p ON p.id = ws.product_id").
		Select("COALESCE(SUM(ws.quantity * p.purchase_price),0)").Row().Scan(&inventoryValue)
	helpers.Success(c, http.StatusOK, "success", gin.H{
		"totalProducts": productCount, "totalCategories": categoryCount, "totalWarehouses": warehouseCount,
		"totalSuppliers": supplierCount, "totalCustomers": customerCount,
		"totalInventoryQuantity": inventoryQuantity, "totalInventoryValue": inventoryValue,
	})
}

func (h *DashboardHandler) Lists(c *gin.Context) {
	db := infra.DB
	var lowStock []models.Product
	db.Where("id IN (SELECT product_id FROM warehouse_stocks GROUP BY product_id HAVING SUM(quantity) <= reorder_level)").Find(&lowStock)
	var outStock []models.Product
	db.Where("id NOT IN (SELECT product_id FROM warehouse_stocks WHERE quantity > 0)").Find(&outStock)
	expiredAt := time.Now()
	var expiring []models.Product
	db.Where("expiration_date > ? AND expiration_date <= ?", expiredAt, expiredAt.AddDate(0, 1, 0)).Find(&expiring)
	var expired []models.Product
	db.Where("expiration_date <= ?", expiredAt).Find(&expired)
	var movements []models.StockMovement
	db.Order("created_at DESC").Limit(20).Find(&movements)
	helpers.Success(c, http.StatusOK, "success", gin.H{"lowStock": lowStock, "outOfStock": outStock, "expiring": expiring, "expired": expired, "recentMovements": movements})
}
