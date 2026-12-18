package repository

import (
	"github.com/invon/inventory/models"
	"gorm.io/gorm"
)

type CatalogRepo struct {
	DB *gorm.DB
}

func RegisterCatalogRepo(db *gorm.DB) *CatalogRepo {
	return &CatalogRepo{DB: db}
}

func (repo *CatalogRepo) CreateCategory(data models.Category) error {
	return repo.DB.Create(&data).Error
}
func (repo *CatalogRepo) ListCategories(search string, page, limit int) ([]models.Category, int64, error) {
	var items []models.Category
	var total int64
	query := repo.DB.Model(&models.Category{})
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}
	query.Count(&total)
	err := query.Preload("Parent").Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *CatalogRepo) GetCategory(id uint) (models.Category, error) {
	var item models.Category
	err := repo.DB.Preload("Parent").First(&item, id).Error
	return item, err
}
func (repo *CatalogRepo) UpdateCategory(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Category{}).Where("id = ?", id).Updates(data).Error
}
func (repo *CatalogRepo) DeleteCategory(id uint) error {
	return repo.DB.Delete(&models.Category{}, id).Error
}

func (repo *CatalogRepo) CreateBrand(data models.Brand) error { return repo.DB.Create(&data).Error }
func (repo *CatalogRepo) ListBrands(search string, page, limit int) ([]models.Brand, int64, error) {
	var items []models.Brand
	var total int64
	query := repo.DB.Model(&models.Brand{})
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *CatalogRepo) GetBrand(id uint) (models.Brand, error) {
	var item models.Brand
	err := repo.DB.First(&item, id).Error
	return item, err
}
func (repo *CatalogRepo) UpdateBrand(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Brand{}).Where("id = ?", id).Updates(data).Error
}
func (repo *CatalogRepo) DeleteBrand(id uint) error { return repo.DB.Delete(&models.Brand{}, id).Error }

func (repo *CatalogRepo) CreateProduct(data models.Product) error { return repo.DB.Create(&data).Error }
func (repo *CatalogRepo) ListProducts(search string, categoryID, brandID *uint, page, limit int) ([]models.Product, int64, error) {
	var items []models.Product
	var total int64
	query := repo.DB.Model(&models.Product{})
	if search != "" {
		query = query.Where("name ILIKE ? OR sku ILIKE ? OR barcode ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}
	if brandID != nil {
		query = query.Where("brand_id = ?", *brandID)
	}
	query.Count(&total)
	err := query.Preload("Category").Preload("Brand").Preload("Unit").Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *CatalogRepo) GetProduct(id uint) (models.Product, error) {
	var item models.Product
	err := repo.DB.Preload("Category").Preload("Brand").Preload("Unit").Preload("Variants").First(&item, id).Error
	return item, err
}
func (repo *CatalogRepo) UpdateProduct(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Product{}).Where("id = ?", id).Updates(data).Error
}
func (repo *CatalogRepo) DeleteProduct(id uint) error {
	return repo.DB.Delete(&models.Product{}, id).Error
}
