package service

import (
	"errors"
	"net/http"

	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/models"
	"github.com/invon/inventory/repository"
)

type CatalogService struct {
	repo *repository.CatalogRepo
}

func RegisterCatalogService(repo *repository.CatalogRepo) *CatalogService {
	return &CatalogService{repo: repo}
}

func (svc *CatalogService) CreateCategory(data dtos.CategoryDto) (int, error) {
	err := svc.repo.CreateCategory(models.Category{Name: data.Name, Description: data.Description, ParentID: data.ParentID, Active: data.Active})
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *CatalogService) ListCategories(search string, page, limit int) ([]models.Category, int64, int, error) {
	items, total, err := svc.repo.ListCategories(search, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *CatalogService) GetCategory(id uint) (models.Category, int, error) {
	item, err := svc.repo.GetCategory(id)
	if err != nil {
		return models.Category{}, http.StatusNotFound, errors.New("Category not found")
	}
	return item, http.StatusOK, nil
}
func (svc *CatalogService) UpdateCategory(id uint, data dtos.CategoryDto) (int, error) {
	err := svc.repo.UpdateCategory(id, map[string]interface{}{"name": data.Name, "description": data.Description, "parent_id": data.ParentID, "active": data.Active})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *CatalogService) DeleteCategory(id uint) (int, error) {
	err := svc.repo.DeleteCategory(id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

func (svc *CatalogService) CreateBrand(data dtos.BrandDto) (int, error) {
	err := svc.repo.CreateBrand(models.Brand{Name: data.Name, Description: data.Description, Active: data.Active})
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *CatalogService) ListBrands(search string, page, limit int) ([]models.Brand, int64, int, error) {
	items, total, err := svc.repo.ListBrands(search, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *CatalogService) GetBrand(id uint) (models.Brand, int, error) {
	item, err := svc.repo.GetBrand(id)
	if err != nil {
		return models.Brand{}, http.StatusNotFound, errors.New("Brand not found")
	}
	return item, http.StatusOK, nil
}
func (svc *CatalogService) UpdateBrand(id uint, data dtos.BrandDto) (int, error) {
	err := svc.repo.UpdateBrand(id, map[string]interface{}{"name": data.Name, "description": data.Description, "active": data.Active})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *CatalogService) DeleteBrand(id uint) (int, error) {
	err := svc.repo.DeleteBrand(id)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

func (svc *CatalogService) CreateProduct(data dtos.ProductDto) (int, error) {
	item := models.Product{SKU: data.SKU, Barcode: data.Barcode, Name: data.Name, Description: data.Description, CategoryID: data.CategoryID,
		BrandID: data.BrandID, UnitID: data.UnitID, PurchasePrice: data.PurchasePrice, SellingPrice: data.SellingPrice,
		MinimumStock: data.MinimumStock, MaximumStock: data.MaximumStock, ReorderLevel: data.ReorderLevel,
		ReorderQuantity: data.ReorderQuantity, BatchNumber: data.BatchNumber, SerialNumber: data.SerialNumber, Active: data.Active}
	err := svc.repo.CreateProduct(item)
	if err != nil {
		return http.StatusConflict, err
	}
	return http.StatusCreated, nil
}
func (svc *CatalogService) ListProducts(search string, categoryID, brandID *uint, page, limit int) ([]models.Product, int64, int, error) {
	items, total, err := svc.repo.ListProducts(search, categoryID, brandID, page, limit)
	if err != nil {
		return nil, 0, http.StatusInternalServerError, err
	}
	return items, total, http.StatusOK, nil
}
func (svc *CatalogService) GetProduct(id uint) (models.Product, int, error) {
	item, err := svc.repo.GetProduct(id)
	if err != nil {
		return models.Product{}, http.StatusNotFound, errors.New("Product not found")
	}
	return item, http.StatusOK, nil
}
func (svc *CatalogService) UpdateProduct(id uint, data dtos.ProductDto) (int, error) {
	values := map[string]interface{}{"sku": data.SKU, "barcode": data.Barcode, "name": data.Name, "description": data.Description,
		"category_id": data.CategoryID, "brand_id": data.BrandID, "unit_id": data.UnitID, "purchase_price": data.PurchasePrice,
		"selling_price": data.SellingPrice, "minimum_stock": data.MinimumStock, "maximum_stock": data.MaximumStock,
		"reorder_level": data.ReorderLevel, "reorder_quantity": data.ReorderQuantity, "batch_number": data.BatchNumber,
		"serial_number": data.SerialNumber, "active": data.Active}
	if err := svc.repo.UpdateProduct(id, values); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
func (svc *CatalogService) DeleteProduct(id uint) (int, error) {
	if err := svc.repo.DeleteProduct(id); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
