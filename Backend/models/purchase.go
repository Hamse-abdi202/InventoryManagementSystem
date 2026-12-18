package models

import (
	"time"

	"gorm.io/gorm"
)

type PurchaseOrder struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ReferenceNumber string         `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	SupplierID      uint           `gorm:"not null;index" json:"supplierId"`
	WarehouseID     uint           `gorm:"not null;index" json:"warehouseId"`
	Status          string         `gorm:"size:30;not null;index" json:"status"`
	Subtotal        float64        `gorm:"type:numeric(18,4);not null;default:0" json:"subtotal"`
	Discount        float64        `gorm:"type:numeric(18,4);not null;default:0" json:"discount"`
	Tax             float64        `gorm:"type:numeric(18,4);not null;default:0" json:"tax"`
	AdditionalCosts float64        `gorm:"type:numeric(18,4);not null;default:0" json:"additionalCosts"`
	Total           float64        `gorm:"type:numeric(18,4);not null;default:0" json:"total"`
	PaidAmount      float64        `gorm:"type:numeric(18,4);not null;default:0" json:"paidAmount"`
	ApprovedByID    *uint          `json:"approvedById"`
	CreatedByID     *uint          `json:"createdById"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Items           []PurchaseItem `gorm:"foreignKey:PurchaseOrderID" json:"items,omitempty"`
}

type PurchaseItem struct {
	ID               uint    `gorm:"primaryKey" json:"id"`
	PurchaseOrderID  uint    `gorm:"not null;index" json:"purchaseOrderId"`
	ProductID        uint    `gorm:"not null;index" json:"productId"`
	VariantID        *uint   `json:"variantId"`
	Quantity         float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
	ReceivedQuantity float64 `gorm:"type:numeric(18,4);not null;default:0" json:"receivedQuantity"`
	UnitCost         float64 `gorm:"type:numeric(18,4);not null" json:"unitCost"`
	Discount         float64 `gorm:"type:numeric(18,4);not null;default:0" json:"discount"`
	Tax              float64 `gorm:"type:numeric(18,4);not null;default:0" json:"tax"`
	LineTotal        float64 `gorm:"type:numeric(18,4);not null" json:"lineTotal"`
}

type PurchaseReceipt struct {
	ID              uint                  `gorm:"primaryKey" json:"id"`
	PurchaseOrderID uint                  `gorm:"not null;index" json:"purchaseOrderId"`
	ReferenceNumber string                `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	ReceivedByID    *uint                 `json:"receivedById"`
	ReceivedAt      time.Time             `json:"receivedAt"`
	CreatedAt       time.Time             `json:"createdAt"`
	Items           []PurchaseReceiptItem `gorm:"foreignKey:PurchaseReceiptID" json:"items,omitempty"`
}

type PurchaseReceiptItem struct {
	ID                uint    `gorm:"primaryKey" json:"id"`
	PurchaseReceiptID uint    `gorm:"not null;index" json:"purchaseReceiptId"`
	PurchaseItemID    uint    `gorm:"not null;index" json:"purchaseItemId"`
	ProductID         uint    `gorm:"not null;index" json:"productId"`
	Quantity          float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
}

type PurchaseReturn struct {
	ID              uint                 `gorm:"primaryKey" json:"id"`
	PurchaseOrderID uint                 `gorm:"not null;index" json:"purchaseOrderId"`
	ReferenceNumber string               `gorm:"size:100;uniqueIndex;not null" json:"referenceNumber"`
	Status          string               `gorm:"size:30;not null" json:"status"`
	Reason          string               `gorm:"type:text" json:"reason"`
	CreatedByID     *uint                `json:"createdById"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
	Items           []PurchaseReturnItem `gorm:"foreignKey:PurchaseReturnID" json:"items,omitempty"`
}

type PurchaseReturnItem struct {
	ID               uint    `gorm:"primaryKey" json:"id"`
	PurchaseReturnID uint    `gorm:"not null;index" json:"purchaseReturnId"`
	ProductID        uint    `gorm:"not null;index" json:"productId"`
	Quantity         float64 `gorm:"type:numeric(18,4);not null" json:"quantity"`
}
