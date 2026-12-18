package models

import (
	"time"

	"gorm.io/gorm"
)

type Supplier struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:200;not null;index" json:"name"`
	Email        string         `gorm:"size:255" json:"email"`
	Phone        string         `gorm:"size:50" json:"phone"`
	Address      string         `gorm:"type:text" json:"address"`
	TaxNumber    string         `gorm:"size:100" json:"taxNumber"`
	PaymentTerms string         `gorm:"size:255" json:"paymentTerms"`
	BankDetails  string         `gorm:"type:text" json:"bankDetails"`
	Balance      float64        `gorm:"type:numeric(18,4);default:0" json:"balance"`
	Active       bool           `gorm:"default:true" json:"active"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Customer struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:200;not null;index" json:"name"`
	Email     string         `gorm:"size:255" json:"email"`
	Phone     string         `gorm:"size:50" json:"phone"`
	Address   string         `gorm:"type:text" json:"address"`
	TaxNumber string         `gorm:"size:100" json:"taxNumber"`
	Balance   float64        `gorm:"type:numeric(18,4);default:0" json:"balance"`
	Active    bool           `gorm:"default:true" json:"active"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
