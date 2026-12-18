package infra

import (
	"fmt"
	"log"

	"github.com/invon/inventory/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	config := Configurations
	dsn := fmt.Sprintf("host=%s user=%s password=%s port=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBUser, config.DBPassword, config.DBPort, config.DBName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database")
	}

	if err := db.AutoMigrate(
		&models.Role{}, 
		&models.Permission{}, 
		&models.RolePermission{}, 
		&models.User{}, 
		&models.UserRole{},
		&models.RefreshToken{}, 
		&models.LoginActivity{}, 
		&models.PasswordReset{},
		&models.Category{},
		 &models.Brand{}, 
		 &models.UnitOfMeasure{}, 
		 &models.Product{}, 
		 &models.ProductVariant{},
		&models.ProductImage{},
	 &models.Warehouse{}, 
	 &models.WarehouseLocation{},
	  &models.WarehouseStock{},
		&models.StockMovement{}, 
		&models.StockAdjustment{}, 
		&models.StockReservation{},
		&models.StockTransfer{}, 
		&models.StockTransferItem{},
		&models.Supplier{},
		 &models.Customer{},
		&models.PurchaseOrder{},
		 &models.PurchaseItem{}, 
		 &models.PurchaseReceipt{}, 
		 &models.PurchaseReceiptItem{},
		&models.PurchaseReturn{}, 
		&models.PurchaseReturnItem{},
		&models.SalesOrder{}, 
		&models.SalesItem{},
		 &models.SalesReturn{},
		  &models.SalesReturnItem{},
		&models.Payment{}, 
		&models.Notification{},
		 &models.AuditLog{},
		  &models.SystemSetting{},
	); err != nil {
		log.Fatal("Failed to migrate database")
	}

	DB = db
	seedRoles(db)
}

func seedRoles(db *gorm.DB) {
	for _, name := range []string{"ADMIN", "EMPLOYEE"} {
		var role models.Role
		db.Where("name = ?", name).FirstOrCreate(&role, models.Role{Name: name, Description: name + " role"})
	}
}
