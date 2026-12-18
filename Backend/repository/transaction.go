package repository

import (
	"errors"
	"fmt"
	"time"

	"github.com/invon/inventory/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionRepo struct{ DB *gorm.DB }

func RegisterTransactionRepo(db *gorm.DB) *TransactionRepo { return &TransactionRepo{DB: db} }

func nextReference(prefix string) string {
	return fmt.Sprintf("%s-%s-%06d", prefix, time.Now().UTC().Format("20060102"), time.Now().UnixNano()%1000000)
}

func (repo *TransactionRepo) CreatePurchase(order models.PurchaseOrder, items []models.PurchaseItem, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		order.ReferenceNumber = nextReference("PO")
		order.Status = "DRAFT"
		order.CreatedByID = &responsibleID
		subtotal := 0.0
		for _, item := range items {
			subtotal += item.UnitCost*item.Quantity - item.Discount + item.Tax
		}
		order.Subtotal = subtotal
		order.Total = subtotal - order.Discount + order.AdditionalCosts
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].PurchaseOrderID = order.ID
			items[i].LineTotal = items[i].UnitCost*items[i].Quantity - items[i].Discount + items[i].Tax
		}
		return tx.Create(&items).Error
	})
}

func (repo *TransactionRepo) ReceivePurchase(orderID uint, receiptItems []models.PurchaseReceiptItem, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var order models.PurchaseOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		if order.Status == "CANCELLED" || order.Status == "COMPLETED" {
			return errors.New("Purchase cannot be received in its current status")
		}
		receipt := models.PurchaseReceipt{PurchaseOrderID: orderID, ReferenceNumber: nextReference("PR"), ReceivedByID: &responsibleID, ReceivedAt: time.Now()}
		if err := tx.Create(&receipt).Error; err != nil {
			return err
		}
		allComplete := true
		for _, received := range receiptItems {
			var item models.PurchaseItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, received.PurchaseItemID).Error; err != nil {
				return err
			}
			if item.PurchaseOrderID != orderID {
				return errors.New("Purchase item does not belong to this order")
			}
			remaining := item.Quantity - item.ReceivedQuantity
			if remaining < received.Quantity {
				return errors.New("Received quantity exceeds ordered quantity")
			}
			if err := tx.Model(&item).Update("received_quantity", item.ReceivedQuantity+received.Quantity).Error; err != nil {
				return err
			}
			if item.ReceivedQuantity+received.Quantity < item.Quantity {
				allComplete = false
			}
			var stock models.WarehouseStock
			balanceBefore := 0.0
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_id = ?", order.WarehouseID, item.ProductID).First(&stock).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				stock = models.WarehouseStock{WarehouseID: order.WarehouseID, ProductID: item.ProductID, Quantity: received.Quantity}
				if err := tx.Create(&stock).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				balanceBefore = stock.Quantity
				if err := tx.Model(&stock).Update("quantity", stock.Quantity+received.Quantity).Error; err != nil {
					return err
				}
			}
			receiptItem := models.PurchaseReceiptItem{PurchaseReceiptID: receipt.ID, PurchaseItemID: item.ID,
				ProductID: item.ProductID, Quantity: received.Quantity}
			if err := tx.Create(&receiptItem).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.StockMovement{WarehouseID: order.WarehouseID, ProductID: item.ProductID, Type: "PURCHASE_RECEIPT",
				Quantity: received.Quantity, BalanceBefore: balanceBefore, BalanceAfter: balanceBefore + received.Quantity,
				ReferenceType: "purchase_receipt", ReferenceID: &receipt.ID, ResponsibleID: &responsibleID}).Error; err != nil {
				return err
			}
		}
		status := "PARTIALLY_RECEIVED"
		if allComplete {
			status = "COMPLETED"
		}
		return tx.Model(&order).Update("status", status).Error
	})
}

func (repo *TransactionRepo) CancelPurchase(orderID, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var order models.PurchaseOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		if order.Status == "COMPLETED" {
			return errors.New("Completed purchases cannot be cancelled")
		}
		return tx.Model(&order).Updates(map[string]interface{}{"status": "CANCELLED", "updated_at": time.Now()}).Error
	})
}

func (repo *TransactionRepo) ListPurchases(status string, page, limit int) ([]models.PurchaseOrder, int64, error) {
	var items []models.PurchaseOrder
	var total int64
	query := repo.DB.Model(&models.PurchaseOrder{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	err := query.Preload("Items").Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}

func (repo *TransactionRepo) GetPurchase(id uint) (models.PurchaseOrder, error) {
	var item models.PurchaseOrder
	err := repo.DB.Preload("Items").First(&item, id).Error
	return item, err
}

func (repo *TransactionRepo) CreateSale(order models.SalesOrder, items []models.SalesItem, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		order.ReferenceNumber = nextReference("SO")
		order.Status = "DRAFT"
		order.CreatedByID = &responsibleID
		subtotal := 0.0
		for _, item := range items {
			subtotal += item.UnitPrice*item.Quantity - item.Discount + item.Tax
		}
		order.Subtotal = subtotal
		order.Total = subtotal - order.Discount
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].SalesOrderID = order.ID
			items[i].LineTotal = items[i].UnitPrice*items[i].Quantity - items[i].Discount + items[i].Tax
		}
		return tx.Create(&items).Error
	})
}

func (repo *TransactionRepo) FulfillSale(orderID uint, fulfillmentItems []models.SalesItem, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var order models.SalesOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		if order.Status == "CANCELLED" || order.Status == "COMPLETED" {
			return errors.New("Sale cannot be fulfilled in its current status")
		}
		allComplete := true
		for _, fulfillment := range fulfillmentItems {
			var item models.SalesItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, fulfillment.ID).Error; err != nil {
				return err
			}
			if item.SalesOrderID != orderID {
				return errors.New("Sales item does not belong to this order")
			}
			remaining := item.Quantity - item.FulfilledQuantity
			if fulfillment.Quantity > remaining {
				return errors.New("Fulfillment quantity exceeds ordered quantity")
			}
			var stock models.WarehouseStock
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_id = ?", order.WarehouseID, item.ProductID).First(&stock).Error; err != nil {
				return errors.New("Insufficient stock")
			}
			available := stock.Quantity - stock.Reserved
			if fulfillment.Quantity > available {
				return errors.New("Insufficient available stock")
			}
			if err := tx.Model(&stock).Update("quantity", stock.Quantity-fulfillment.Quantity).Error; err != nil {
				return err
			}
			if err := tx.Model(&item).Update("fulfilled_quantity", item.FulfilledQuantity+fulfillment.Quantity).Error; err != nil {
				return err
			}
			if item.FulfilledQuantity+fulfillment.Quantity < item.Quantity {
				allComplete = false
			}
			if err := tx.Create(&models.StockMovement{WarehouseID: order.WarehouseID, ProductID: item.ProductID, Type: "SALE",
				Quantity: -fulfillment.Quantity, BalanceBefore: stock.Quantity, BalanceAfter: stock.Quantity - fulfillment.Quantity,
				ReferenceType: "sales_order", ReferenceID: &order.ID, ResponsibleID: &responsibleID}).Error; err != nil {
				return err
			}
		}
		status := "PARTIALLY_FULFILLED"
		if allComplete {
			status = "COMPLETED"
		}
		return tx.Model(&order).Update("status", status).Error
	})
}

func (repo *TransactionRepo) CancelSale(orderID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var order models.SalesOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		if order.Status == "COMPLETED" {
			return errors.New("Completed sales cannot be cancelled")
		}
		return tx.Model(&order).Update("status", "CANCELLED").Error
	})
}

func (repo *TransactionRepo) ListSales(status string, page, limit int) ([]models.SalesOrder, int64, error) {
	var items []models.SalesOrder
	var total int64
	query := repo.DB.Model(&models.SalesOrder{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)
	err := query.Preload("Items").Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}

func (repo *TransactionRepo) GetSale(id uint) (models.SalesOrder, error) {
	var item models.SalesOrder
	err := repo.DB.Preload("Items").First(&item, id).Error
	return item, err
}

func (repo *TransactionRepo) RecordPayment(data models.Payment) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		data.PaymentReference = nextReference("PAY")
		data.Status = "COMPLETED"
		data.PaidAt = time.Now()
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		if data.TransactionType == "PURCHASE" {
			var order models.PurchaseOrder
			if err := tx.First(&order, data.TransactionID).Error; err != nil {
				return err
			}
			if data.Amount > order.Total-order.PaidAmount {
				return errors.New("Payment exceeds outstanding balance")
			}
			return tx.Model(&order).Update("paid_amount", order.PaidAmount+data.Amount).Error
		}
		var order models.SalesOrder
		if err := tx.First(&order, data.TransactionID).Error; err != nil {
			return err
		}
		if data.Amount > order.Total-order.PaidAmount {
			return errors.New("Payment exceeds outstanding balance")
		}
		return tx.Model(&order).Update("paid_amount", order.PaidAmount+data.Amount).Error
	})
}
