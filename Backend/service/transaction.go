package service

import (
	"net/http"

	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/models"
	"github.com/invon/inventory/repository"
)

type TransactionService struct{ repo *repository.TransactionRepo }

func RegisterTransactionService(repo *repository.TransactionRepo) *TransactionService {
	return &TransactionService{repo: repo}
}

func (svc *TransactionService) CreatePurchase(data dtos.PurchaseOrderDto, responsibleID uint) (int, error) {
	order := models.PurchaseOrder{SupplierID: data.SupplierID, WarehouseID: data.WarehouseID,
		Discount: data.Discount, AdditionalCosts: data.AdditionalCosts}
	items := make([]models.PurchaseItem, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.PurchaseItem{ProductID: item.ProductID, Quantity: item.Quantity,
			UnitCost: item.UnitCost, Discount: item.Discount, Tax: item.Tax})
	}
	if err := svc.repo.CreatePurchase(order, items, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusCreated, nil
}
func (svc *TransactionService) ReceivePurchase(orderID uint, data dtos.PurchaseReceiptDto, responsibleID uint) (int, error) {
	items := make([]models.PurchaseReceiptItem, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.PurchaseReceiptItem{PurchaseItemID: item.PurchaseItemID, Quantity: item.Quantity})
	}
	if err := svc.repo.ReceivePurchase(orderID, items, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *TransactionService) CancelPurchase(orderID, responsibleID uint) (int, error) {
	if err := svc.repo.CancelPurchase(orderID, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *TransactionService) ListPurchases(status string, page, limit int) ([]models.PurchaseOrder, int64, int, error) {
	items, total, err := svc.repo.ListPurchases(status, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *TransactionService) GetPurchase(id uint) (models.PurchaseOrder, int, error) {
	item, err := svc.repo.GetPurchase(id)
	if err != nil {
		return models.PurchaseOrder{}, http.StatusNotFound, err
	}
	return item, http.StatusOK, nil
}
func (svc *TransactionService) CreateSale(data dtos.SalesOrderDto, responsibleID uint) (int, error) {
	order := models.SalesOrder{CustomerID: data.CustomerID, WarehouseID: data.WarehouseID, Discount: data.Discount}
	items := make([]models.SalesItem, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.SalesItem{ProductID: item.ProductID, Quantity: item.Quantity,
			UnitPrice: item.UnitPrice, Discount: item.Discount, Tax: item.Tax})
	}
	if err := svc.repo.CreateSale(order, items, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusCreated, nil
}
func (svc *TransactionService) FulfillSale(orderID uint, data dtos.SalesFulfillmentDto, responsibleID uint) (int, error) {
	items := make([]models.SalesItem, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.SalesItem{ID: item.SalesItemID, Quantity: item.Quantity})
	}
	if err := svc.repo.FulfillSale(orderID, items, responsibleID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *TransactionService) CancelSale(orderID uint) (int, error) {
	if err := svc.repo.CancelSale(orderID); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}
func (svc *TransactionService) ListSales(status string, page, limit int) ([]models.SalesOrder, int64, int, error) {
	items, total, err := svc.repo.ListSales(status, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *TransactionService) GetSale(id uint) (models.SalesOrder, int, error) {
	item, err := svc.repo.GetSale(id)
	if err != nil {
		return models.SalesOrder{}, http.StatusNotFound, err
	}
	return item, http.StatusOK, nil
}
func (svc *TransactionService) RecordPayment(data dtos.PaymentDto, responsibleID uint) (int, error) {
	payment := models.Payment{TransactionType: data.TransactionType, TransactionID: data.TransactionID,
		Amount: data.Amount, Method: data.Method, RecordedByID: &responsibleID}
	if err := svc.repo.RecordPayment(payment); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusCreated, nil
}
