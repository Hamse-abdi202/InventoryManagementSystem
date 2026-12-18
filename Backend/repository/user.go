package repository

import (
	"time"

	"github.com/invon/inventory/models"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

func RegisterUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{DB: db}
}

func (repo *UserRepo) CreateUser(data models.User) error {
	return repo.DB.Create(&data).Error
}

func (repo *UserRepo) GetUserByEmail(email string) (models.User, error) {
	var user models.User
	err := repo.DB.Preload("Roles").Where("email_address = ?", email).First(&user).Error
	return user, err
}

func (repo *UserRepo) GetUserByID(id uint) (models.User, error) {
	var user models.User
	err := repo.DB.Preload("Roles").First(&user, id).Error
	return user, err
}

func (repo *UserRepo) ListUsers(page, limit int) ([]models.User, int64, error) {
	var users []models.User
	var total int64
	repo.DB.Model(&models.User{}).Count(&total)
	offset := (page - 1) * limit
	err := repo.DB.Preload("Roles").Offset(offset).Limit(limit).Order("id DESC").Find(&users).Error
	return users, total, err
}

func (repo *UserRepo) UpdateUser(id uint, updates map[string]interface{}) error {
	return repo.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
}

func (repo *UserRepo) DeleteUser(id uint) error {
	return repo.DB.Delete(&models.User{}, id).Error
}

func (repo *UserRepo) UpdateLastLoginAt(id uint) error {
	now := time.Now()
	return repo.DB.Model(&models.User{}).Where("id = ?", id).Update("last_login_at", now).Error
}

func (repo *UserRepo) SaveRefreshToken(token models.RefreshToken) error {
	return repo.DB.Create(&token).Error
}

func (repo *UserRepo) RevokeRefreshToken(tokenHash string) error {
	now := time.Now()
	return repo.DB.Model(&models.RefreshToken{}).Where("token_hash = ? AND revoked_at IS NULL", tokenHash).Update("revoked_at", now).Error
}

func (repo *UserRepo) ValidRefreshToken(tokenHash string) (models.RefreshToken, error) {
	var token models.RefreshToken
	err := repo.DB.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, time.Now()).First(&token).Error
	return token, err
}
