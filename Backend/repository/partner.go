package repository

import (
	"github.com/invon/inventory/models"
	"gorm.io/gorm"
)

type PartnerRepo struct{ DB *gorm.DB }

func RegisterPartnerRepo(db *gorm.DB) *PartnerRepo { return &PartnerRepo{DB: db} }

func (repo *PartnerRepo) CreateSupplier(data models.Supplier) error {
	return repo.DB.Create(&data).Error
}
func (repo *PartnerRepo) ListSuppliers(search string, page, limit int) ([]models.Supplier, int64, error) {
	var items []models.Supplier
	var total int64
	query := repo.DB.Model(&models.Supplier{})
	if search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *PartnerRepo) GetSupplier(id uint) (models.Supplier, error) {
	var item models.Supplier
	err := repo.DB.First(&item, id).Error
	return item, err
}
func (repo *PartnerRepo) UpdateSupplier(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Supplier{}).Where("id = ?", id).Updates(data).Error
}
func (repo *PartnerRepo) DeleteSupplier(id uint) error {
	return repo.DB.Delete(&models.Supplier{}, id).Error
}

func (repo *PartnerRepo) CreateCustomer(data models.Customer) error {
	return repo.DB.Create(&data).Error
}
func (repo *PartnerRepo) ListCustomers(search string, page, limit int) ([]models.Customer, int64, error) {
	var items []models.Customer
	var total int64
	query := repo.DB.Model(&models.Customer{})
	if search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Order("id DESC").Find(&items).Error
	return items, total, err
}
func (repo *PartnerRepo) GetCustomer(id uint) (models.Customer, error) {
	var item models.Customer
	err := repo.DB.First(&item, id).Error
	return item, err
}
func (repo *PartnerRepo) UpdateCustomer(id uint, data map[string]interface{}) error {
	return repo.DB.Model(&models.Customer{}).Where("id = ?", id).Updates(data).Error
}
func (repo *PartnerRepo) DeleteCustomer(id uint) error {
	return repo.DB.Delete(&models.Customer{}, id).Error
}
