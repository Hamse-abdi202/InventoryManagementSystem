package models

import (
	"time"

	"gorm.io/gorm"
)

type Warehouse struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:150;uniqueIndex;not null" json:"name"`
	Code      string         `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Address   string         `gorm:"size:500" json:"address"`
	City      string         `gorm:"size:100" json:"city"`
	Country   string         `gorm:"size:100" json:"country"`
	Active    bool           `gorm:"default:true" json:"active"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type WarehouseLocation struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	WarehouseID uint      `gorm:"not null;index" json:"warehouseId"`
	Zone        string    `gorm:"size:100" json:"zone"`
	Aisle       string    `gorm:"size:100" json:"aisle"`
	Shelf       string    `gorm:"size:100" json:"shelf"`
	Bin         string    `gorm:"size:100" json:"bin"`
	Code        string    `gorm:"size:100;uniqueIndex" json:"code"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type WarehouseStock struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	WarehouseID uint      `gorm:"not null;uniqueIndex:idx_stock;index" json:"warehouseId"`
	ProductID   uint      `gorm:"not null;uniqueIndex:idx_stock;index" json:"productId"`
	VariantID   *uint     `gorm:"uniqueIndex:idx_stock_variant" json:"variantId"`
	Quantity    float64   `gorm:"type:numeric(18,4);not null;default:0" json:"quantity"`
	Reserved    float64   `gorm:"type:numeric(18,4);not null;default:0" json:"reserved"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type StockMovement struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	WarehouseID   uint      `gorm:"not null;index" json:"warehouseId"`
	ProductID     uint      `gorm:"not null;index" json:"productId"`
	VariantID     *uint     `json:"variantId"`
	Type          string    `gorm:"size:30;not null;index" json:"type"`
	Quantity      float64   `gorm:"type:numeric(18,4);not null" json:"quantity"`
	BalanceBefore float64   `gorm:"type:numeric(18,4);not null" json:"balanceBefore"`
	BalanceAfter  float64   `gorm:"type:numeric(18,4);not null" json:"balanceAfter"`
	ReferenceType string    `gorm:"size:50" json:"referenceType"`
	ReferenceID   *uint     `json:"referenceId"`
	Reason        string    `gorm:"size:500" json:"reason"`
	ResponsibleID *uint     `gorm:"index" json:"responsibleId"`
	CreatedAt     time.Time `gorm:"index" json:"createdAt"`
}

type StockAdjustment struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	WarehouseID   uint      `gorm:"not null;index" json:"warehouseId"`
	ProductID     uint      `gorm:"not null;index" json:"productId"`
	ExpectedQty   float64   `gorm:"type:numeric(18,4)" json:"expectedQty"`
	ActualQty     float64   `gorm:"type:numeric(18,4)" json:"actualQty"`
	Difference    float64   `gorm:"type:numeric(18,4)" json:"difference"`
	Reason        string    `gorm:"size:500" json:"reason"`
	ResponsibleID *uint     `json:"responsibleId"`
	CreatedAt     time.Time `gorm:"index" json:"createdAt"`
}

type StockReservation struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	WarehouseID  uint       `gorm:"not null;index" json:"warehouseId"`
	ProductID    uint       `gorm:"not null;index" json:"productId"`
	SalesOrderID *uint      `gorm:"index" json:"salesOrderId"`
	Quantity     float64    `gorm:"type:numeric(18,4);not null" json:"quantity"`
	Status       string     `gorm:"size:30;not null;index" json:"status"`
	ExpiresAt    *time.Time `json:"expiresAt"`
	CreatedByID  *uint      `json:"createdById"`
	ReleasedAt   *time.Time `json:"releasedAt"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type StockTransfer struct {
	ID                     uint      `gorm:"primaryKey" json:"id"`
	ReferenceNumber        string    `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	SourceWarehouseID      uint      `gorm:"not null;index" json:"sourceWarehouseId"`
	DestinationWarehouseID uint      `gorm:"not null;index" json:"destinationWarehouseId"`
	Status                 string    `gorm:"size:30;not null;index" json:"status"`
	Notes                  string    `gorm:"type:text" json:"notes"`
	RequestedByID          *uint     `json:"requestedById"`
	ApprovedByID           *uint     `json:"approvedById"`
	CompletedByID          *uint     `json:"completedById"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}

type StockTransferItem struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	TransferID uint    `gorm:"not null;index" json:"transferId"`
	ProductID  uint    `gorm:"not null;index" json:"productId"`
	VariantID  *uint   `json:"variantId"`
	Quantity   float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
}
