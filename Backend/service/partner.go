package service

import (
	"net/http"

	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/models"
	"github.com/invon/inventory/repository"
)

type PartnerService struct{ repo *repository.PartnerRepo }

func RegisterPartnerService(repo *repository.PartnerRepo) *PartnerService {
	return &PartnerService{repo: repo}
}

func (svc *PartnerService) CreateSupplier(data dtos.SupplierDto) (int, error) {
	err := svc.repo.CreateSupplier(models.Supplier{Name: data.Name, Email: data.Email, Phone: data.Phone, Address: data.Address,
		TaxNumber: data.TaxNumber, PaymentTerms: data.PaymentTerms, BankDetails: data.BankDetails, Active: data.Active})
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *PartnerService) ListSuppliers(search string, page, limit int) ([]models.Supplier, int64, int, error) {
	items, total, err := svc.repo.ListSuppliers(search, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *PartnerService) GetSupplier(id uint) (models.Supplier, int, error) {
	item, err := svc.repo.GetSupplier(id)
	if err != nil {
		return models.Supplier{}, http.StatusNotFound, err
	}
	return item, http.StatusOK, nil
}
func (svc *PartnerService) UpdateSupplier(id uint, data dtos.SupplierDto) (int, error) {
	err := svc.repo.UpdateSupplier(id, map[string]interface{}{"name": data.Name, "email": data.Email, "phone": data.Phone,
		"address": data.Address, "tax_number": data.TaxNumber, "payment_terms": data.PaymentTerms, "bank_details": data.BankDetails, "active": data.Active})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *PartnerService) DeleteSupplier(id uint) (int, error) {
	if err := svc.repo.DeleteSupplier(id); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

func (svc *PartnerService) CreateCustomer(data dtos.CustomerDto) (int, error) {
	err := svc.repo.CreateCustomer(models.Customer{Name: data.Name, Email: data.Email, Phone: data.Phone, Address: data.Address, TaxNumber: data.TaxNumber, Active: data.Active})
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *PartnerService) ListCustomers(search string, page, limit int) ([]models.Customer, int64, int, error) {
	items, total, err := svc.repo.ListCustomers(search, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *PartnerService) GetCustomer(id uint) (models.Customer, int, error) {
	item, err := svc.repo.GetCustomer(id)
	if err != nil {
		return models.Customer{}, http.StatusNotFound, err
	}
	return item, http.StatusOK, nil
}
func (svc *PartnerService) UpdateCustomer(id uint, data dtos.CustomerDto) (int, error) {
	err := svc.repo.UpdateCustomer(id, map[string]interface{}{"name": data.Name, "email": data.Email, "phone": data.Phone,
		"address": data.Address, "tax_number": data.TaxNumber, "active": data.Active})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *PartnerService) DeleteCustomer(id uint) (int, error) {
	if err := svc.repo.DeleteCustomer(id); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
