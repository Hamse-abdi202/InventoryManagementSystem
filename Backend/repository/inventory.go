package repository

import (
	"errors"
	"time"

	"github.com/invon/inventory/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type InventoryRepo struct {
	DB *gorm.DB
}

func RegisterInventoryRepo(db *gorm.DB) *InventoryRepo {
	return &InventoryRepo{DB: db}
}

func (repo *InventoryRepo) CreateWarehouse(data models.Warehouse) error {
	return repo.DB.Create(&data).Error
}
func (repo *InventoryRepo) ListWarehouses(search string, page, limit int) ([]models.Warehouse, int64, error) {
	var items []models.Warehouse
	var total int64
	query := repo.DB.Model(&models.Warehouse{})
	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *InventoryRepo) GetWarehouse(id uint) (models.Warehouse, error) {
	var item models.Warehouse
	err := repo.DB.First(&item, id).Error
	return item, err
}
func (repo *InventoryRepo) UpdateWarehouse(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Warehouse{}).Where("id = ?", id).Updates(data).Error
}
func (repo *InventoryRepo) DeleteWarehouse(id uint) error {
	return repo.DB.Delete(&models.Warehouse{}, id).Error
}

func (repo *InventoryRepo) AdjustStock(data models.StockAdjustment, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var stock models.WarehouseStock
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("warehouse_id = ? AND product_id = ?", data.WarehouseID, data.ProductID).First(&stock).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stock = models.WarehouseStock{WarehouseID: data.WarehouseID, ProductID: data.ProductID, Quantity: 0}
			if err := tx.Create(&stock).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		before := stock.Quantity
		after := data.ActualQty
		if after < 0 {
			return errors.New("Stock cannot become negative")
		}
		if err := tx.Model(&stock).Update("quantity", after).Error; err != nil {
			return err
		}
		data.ResponsibleID = &responsibleID
		data.ExpectedQty = before
		data.Difference = after - before
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		movementType := "ADJUSTMENT_IN"
		if after < before {
			movementType = "ADJUSTMENT_OUT"
		}
		return tx.Create(&models.StockMovement{
			WarehouseID: data.WarehouseID, ProductID: data.ProductID,
			Type: movementType, Quantity: data.Difference, BalanceBefore: before, BalanceAfter: after,
			ReferenceType: "stock_adjustment", ReferenceID: &data.ID, Reason: data.Reason, ResponsibleID: &responsibleID,
		}).Error
	})
}

func (repo *InventoryRepo) MoveStock(warehouseID, productID uint, quantity float64, moveType, reason string, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var stock models.WarehouseStock
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("warehouse_id = ? AND product_id = ?", warehouseID, productID).First(&stock).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stock = models.WarehouseStock{WarehouseID: warehouseID, ProductID: productID}
			if err := tx.Create(&stock).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		before := stock.Quantity
		after := before + quantity
		if after < 0 {
			return errors.New("Stock cannot become negative")
		}
		if err := tx.Model(&stock).Update("quantity", after).Error; err != nil {
			return err
		}
		return tx.Create(&models.StockMovement{
			WarehouseID: warehouseID, ProductID: productID, Type: moveType, Quantity: quantity,
			BalanceBefore: before, BalanceAfter: after, Reason: reason, ResponsibleID: &responsibleID,
		}).Error
	})
}

func (repo *InventoryRepo) ReserveStock(warehouseID, productID uint, quantity float64, salesOrderID *uint, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var stock models.WarehouseStock
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("warehouse_id = ? AND product_id = ?", warehouseID, productID).First(&stock).Error
		if err != nil {
			return err
		}
		available := stock.Quantity - stock.Reserved
		if quantity > available {
			return errors.New("Insufficient available stock")
		}
		if err := tx.Model(&stock).Update("reserved", stock.Reserved+quantity).Error; err != nil {
			return err
		}
		return tx.Create(&models.StockReservation{WarehouseID: warehouseID, ProductID: productID, SalesOrderID: salesOrderID,
			Quantity: quantity, Status: "RESERVED", CreatedByID: &responsibleID}).Error
	})
}

func (repo *InventoryRepo) ReleaseReservation(id uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var reservation models.StockReservation
		if err := tx.First(&reservation, id).Error; err != nil {
			return err
		}
		if reservation.Status != "RESERVED" {
			return errors.New("Reservation is not active")
		}
		var stock models.WarehouseStock
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("warehouse_id = ? AND product_id = ?", reservation.WarehouseID, reservation.ProductID).First(&stock).Error; err != nil {
			return err
		}
		released := stock.Reserved - reservation.Quantity
		if released < 0 {
			released = 0
		}
		if err := tx.Model(&stock).Update("reserved", released).Error; err != nil {
			return err
		}
		now := time.Now()
		return tx.Model(&reservation).Updates(map[string]interface{}{"status": "RELEASED", "released_at": now}).Error
	})
}

func (repo *InventoryRepo) Transfer(data models.StockTransfer, items []models.StockTransferItem, responsibleID uint) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			var source models.WarehouseStock
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_id = ?", data.SourceWarehouseID, item.ProductID).First(&source).Error; err != nil {
				return errors.New("Insufficient stock in source warehouse")
			}
			if source.Quantity-source.Reserved < item.Quantity {
				return errors.New("Insufficient available stock")
			}
			if err := tx.Model(&source).Update("quantity", source.Quantity-item.Quantity).Error; err != nil {
				return err
			}
			var destination models.WarehouseStock
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("warehouse_id = ? AND product_id = ?", data.DestinationWarehouseID, item.ProductID).First(&destination).Error
			destinationBefore := 0.0
			if errors.Is(err, gorm.ErrRecordNotFound) {
				destination = models.WarehouseStock{WarehouseID: data.DestinationWarehouseID, ProductID: item.ProductID, Quantity: item.Quantity}
				if err := tx.Create(&destination).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				destinationBefore = destination.Quantity
				if err := tx.Model(&destination).Update("quantity", destination.Quantity+item.Quantity).Error; err != nil {
					return err
				}
			}
			if err := tx.Create(&models.StockMovement{WarehouseID: data.SourceWarehouseID, ProductID: item.ProductID, Type: "TRANSFER_OUT",
				Quantity: -item.Quantity, BalanceBefore: source.Quantity, BalanceAfter: source.Quantity - item.Quantity, ResponsibleID: &responsibleID}).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.StockMovement{WarehouseID: data.DestinationWarehouseID, ProductID: item.ProductID, Type: "TRANSFER_IN",
				Quantity: item.Quantity, BalanceBefore: destinationBefore, BalanceAfter: destinationBefore + item.Quantity, ResponsibleID: &responsibleID}).Error; err != nil {
				return err
			}
		}
		data.Status = "COMPLETED"
		data.CompletedByID = &responsibleID
		if err := tx.Create(&data).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].TransferID = data.ID
		}
		return tx.Create(&items).Error
	})
}

func (repo *InventoryRepo) ListMovements(productID, warehouseID *uint, page, limit int) ([]models.StockMovement, int64, error) {
	var items []models.StockMovement
	var total int64
	query := repo.DB.Model(&models.StockMovement{})
	if productID != nil {
		query = query.Where("product_id = ?", *productID)
	}
	if warehouseID != nil {
		query = query.Where("warehouse_id = ?", *warehouseID)
	}
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Order("created_at DESC").Find(&items).Error
	return items, total, err
}
