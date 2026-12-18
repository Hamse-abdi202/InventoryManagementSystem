package models

import (
	"time"

	"gorm.io/gorm"
)

type SalesOrder struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ReferenceNumber string         `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	CustomerID      *uint          `gorm:"index" json:"customerId"`
	WarehouseID     uint           `gorm:"not null;index" json:"warehouseId"`
	Status          string         `gorm:"size:30;not null;index" json:"status"`
	Subtotal        float64        `gorm:"type:numeric(18,4);not null;default:0" json:"subtotal"`
	Discount        float64        `gorm:"type:numeric(18,4);not null;default:0" json:"discount"`
	Tax             float64        `gorm:"type:numeric(18,4);not null;default:0" json:"tax"`
	Total           float64        `gorm:"type:numeric(18,4);not null;default:0" json:"total"`
	PaidAmount      float64        `gorm:"type:numeric(18,4);not null;default:0" json:"paidAmount"`
	CreatedByID     *uint          `json:"createdById"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Items           []SalesItem    `gorm:"foreignKey:SalesOrderID" json:"items,omitempty"`
}

type SalesItem struct {
	ID                uint    `gorm:"primaryKey" json:"id"`
	SalesOrderID      uint    `gorm:"not null;index" json:"salesOrderId"`
	ProductID         uint    `gorm:"not null;index" json:"productId"`
	VariantID         *uint   `json:"variantId"`
	Quantity          float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
	FulfilledQuantity float64 `gorm:"type:numeric(18,4);not null;default:0" json:"fulfilledQuantity"`
	UnitPrice         float64 `gorm:"type:numeric(18,4);not null" json:"unitPrice"`
	CostPrice         float64 `gorm:"type:numeric(18,4);not null;default:0" json:"costPrice"`
	Discount          float64 `gorm:"type:numeric(18,4);not null;default:0" json:"discount"`
	Tax               float64 `gorm:"type:numeric(18,4);not null;default:0" json:"tax"`
	LineTotal         float64 `gorm:"type:numeric(18,4);not null" json:"lineTotal"`
}

type SalesReturn struct {
	ID              uint              `gorm:"primaryKey" json:"id"`
	SalesOrderID    uint              `gorm:"not null;index" json:"salesOrderId"`
	ReferenceNumber string            `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	Status          string            `gorm:"size:30;not null" json:"status"`
	Reason          string            `gorm:"type:text" json:"reason"`
	CreatedByID     *uint             `json:"createdById"`
	CreatedAt       time.Time         `json:"createdAt"`
	UpdatedAt       time.Time         `json:"updatedAt"`
	Items           []SalesReturnItem `gorm:"foreignKey:SalesReturnID" json:"items,omitempty"`
}

type SalesReturnItem struct {
	ID            uint    `gorm:"primaryKey" json:"id"`
	SalesReturnID uint    `gorm:"not null;index" json:"salesReturnId"`
	ProductID     uint    `gorm:"not null;index" json:"productId"`
	Quantity      float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
	RefundAmount  float64 `gorm:"type:numeric(18,4);not null" json:"refundAmount"`
}
