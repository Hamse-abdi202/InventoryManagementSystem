package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:150;uniqueIndex;not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	ParentID    *uint          `gorm:"index" json:"parentId"`
	Parent      *Category      `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Active      bool           `gorm:"default:true" json:"active"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Brand struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:150;uniqueIndex;not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Active      bool           `gorm:"default:true" json:"active"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type UnitOfMeasure struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Abbreviation string    `gorm:"size:20;uniqueIndex;not null" json:"abbreviation"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Product struct {
	ID              uint             `gorm:"primaryKey" json:"id"`
	SKU             string           `gorm:"size:100;uniqueIndex;not null" json:"sku"`
	Barcode         string           `gorm:"size:100;uniqueIndex" json:"barcode"`
	Name            string           `gorm:"size:200;not null;index" json:"name"`
	Description     string           `gorm:"type:text" json:"description"`
	CategoryID      *uint            `gorm:"index" json:"categoryId"`
	Category        *Category        `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	BrandID         *uint            `gorm:"index" json:"brandId"`
	Brand           *Brand           `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	UnitID          uint             `gorm:"not null" json:"unitId"`
	Unit            UnitOfMeasure    `gorm:"foreignKey:UnitID" json:"unit"`
	PurchasePrice   float64          `gorm:"type:numeric(18,4);not null" json:"purchasePrice"`
	SellingPrice    float64          `gorm:"type:numeric(18,4);not null" json:"sellingPrice"`
	MinimumStock    float64          `gorm:"type:numeric(18,4);default:0" json:"minimumStock"`
	MaximumStock    float64          `gorm:"type:numeric(18,4);default:0" json:"maximumStock"`
	ReorderLevel    float64          `gorm:"type:numeric(18,4);default:0" json:"reorderLevel"`
	ReorderQuantity float64          `gorm:"type:numeric(18,4);default:0" json:"reorderQuantity"`
	BatchNumber     string           `gorm:"size:100" json:"batchNumber"`
	SerialNumber    string           `gorm:"size:100" json:"serialNumber"`
	ExpirationDate  *time.Time       `gorm:"index" json:"expirationDate"`
	Active          bool             `gorm:"default:true" json:"active"`
	Variants        []ProductVariant `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	CreatedByID     *uint            `json:"createdById"`
	UpdatedByID     *uint            `json:"updatedById"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt   `gorm:"index" json:"-"`
}

type ProductVariant struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProductID     uint      `gorm:"not null;index" json:"productId"`
	Name          string    `gorm:"size:150;not null" json:"name"`
	SKU           string    `gorm:"size:100;uniqueIndex" json:"sku"`
	Barcode       string    `gorm:"size:100;uniqueIndex" json:"barcode"`
	Size          string    `gorm:"size:50" json:"size"`
	Color         string    `gorm:"size:50" json:"color"`
	Model         string    `gorm:"size:50" json:"model"`
	PurchasePrice float64   `gorm:"type:numeric(18,4)" json:"purchasePrice"`
	SellingPrice  float64   `gorm:"type:numeric(18,4)" json:"sellingPrice"`
	Active        bool      `gorm:"default:true" json:"active"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type ProductImage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"not null;index" json:"productId"`
	URL       string    `gorm:"size:500;not null" json:"url"`
	IsPrimary bool      `json:"isPrimary"`
	CreatedAt time.Time `json:"createdAt"`
}
