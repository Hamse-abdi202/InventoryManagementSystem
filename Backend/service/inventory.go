package service

import (
	"errors"
	"net/http"
	"time"

	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/models"
	"github.com/invon/inventory/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepo
}

func RegisterInventoryService(repo *repository.InventoryRepo) *InventoryService {
	return &InventoryService{repo: repo}
}

func (svc *InventoryService) CreateWarehouse(data dtos.WarehouseDto) (int, error) {
	err := svc.repo.CreateWarehouse(models.Warehouse{Name: data.Name, Code: data.Code, Address: data.Address, City: data.City, Country: data.Country, Active: data.Active})
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *InventoryService) ListWarehouses(search string, page, limit int) ([]models.Warehouse, int64, int, error) {
	items, total, err := svc.repo.ListWarehouses(search, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *InventoryService) GetWarehouse(id uint) (models.Warehouse, int, error) {
	item, err := svc.repo.GetWarehouse(id)
	if err != nil {
		return models.Warehouse{}, http.StatusNotFound, errors.New("Warehouse not found")
	}
	return item, http.StatusOK, nil
}
func (svc *InventoryService) UpdateWarehouse(id uint, data dtos.WarehouseDto) (int, error) {
	err := svc.repo.UpdateWarehouse(id, map[string]interface{}{"name": data.Name, "code": data.Code, "address": data.Address, "city": data.City, "country": data.Country, "active": data.Active})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) DeleteWarehouse(id uint) (int, error) {
	if err := svc.repo.DeleteWarehouse(id); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) AdjustStock(data dtos.StockAdjustmentDto, responsibleID uint) (int, error) {
	err := svc.repo.AdjustStock(models.StockAdjustment{WarehouseID: data.WarehouseID, ProductID: data.ProductID, ActualQty: data.ActualQty, Reason: data.Reason}, responsibleID)
	if err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) StockIn(data dtos.StockMoveDto, responsibleID uint) (int, error) {
	if err := svc.repo.MoveStock(data.WarehouseID, data.ProductID, data.Quantity, "STOCK_IN", data.Reason, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) StockOut(data dtos.StockMoveDto, responsibleID uint) (int, error) {
	if err := svc.repo.MoveStock(data.WarehouseID, data.ProductID, -data.Quantity, "STOCK_OUT", data.Reason, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) ReserveStock(warehouseID, productID uint, quantity float64, salesOrderID *uint, responsibleID uint) (int, error) {
	if err := svc.repo.ReserveStock(warehouseID, productID, quantity, salesOrderID, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) ReleaseReservation(id uint) (int, error) {
	if err := svc.repo.ReleaseReservation(id); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *InventoryService) Transfer(data dtos.StockTransferDto, responsibleID uint) (int, error) {
	reference := "TR-" + time.Now().UTC().Format("20060102-150405")
	transfer := models.StockTransfer{ReferenceNumber: reference, SourceWarehouseID: data.SourceWarehouseID,
		DestinationWarehouseID: data.DestinationWarehouseID, Notes: data.Notes, RequestedByID: &responsibleID}
	items := make([]models.StockTransferItem, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.StockTransferItem{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	if err := svc.repo.Transfer(transfer, items, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusCreated, nil
}
func (svc *InventoryService) ListMovements(productID, warehouseID *uint, page, limit int) ([]models.StockMovement, int64, int, error) {
	items, total, err := svc.repo.ListMovements(productID, warehouseID, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
