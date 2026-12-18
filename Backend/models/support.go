package models

import (
	"time"

	"gorm.io/gorm"
)

type Payment struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PaymentReference string    `gorm:"size:100;uniqueIndex;not null" json:"paymentReference"`
	TransactionType  string    `gorm:"size:30;not null;index" json:"transactionType"`
	TransactionID    uint      `gorm:"not null;index" json:"transactionId"`
	SupplierID       *uint     `gorm:"index" json:"supplierId"`
	CustomerID       *uint     `gorm:"index" json:"customerId"`
	Amount           float64   `gorm:"type:numeric(18,4);not null" json:"amount"`
	Method           string    `gorm:"size:50;not null" json:"method"`
	Status           string    `gorm:"size:30;not null" json:"status"`
	RecordedByID     *uint     `json:"recordedById"`
	PaidAt           time.Time `json:"paidAt"`
	CreatedAt        time.Time `json:"createdAt"`
}

type Notification struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    *uint      `gorm:"index" json:"userId"`
	Type      string     `gorm:"size:50;not null;index" json:"type"`
	Title     string     `gorm:"size:200;not null" json:"title"`
	Message   string     `gorm:"type:text" json:"message"`
	ReadAt    *time.Time `json:"readAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     *uint     `gorm:"index" json:"userId"`
	Action     string    `gorm:"size:100;not null;index" json:"action"`
	EntityType string    `gorm:"size:100;not null;index" json:"entityType"`
	EntityID   *uint     `gorm:"index" json:"entityId"`
	OldValue   string    `gorm:"type:text" json:"oldValue"`
	NewValue   string    `gorm:"type:text" json:"newValue"`
	IPAddress  string    `gorm:"size:64" json:"ipAddress"`
	CreatedAt  time.Time `gorm:"index" json:"createdAt"`
}

type SystemSetting struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Key       string         `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value     string         `gorm:"type:text;not null" json:"value"`
	UpdatedBy *uint          `json:"updatedBy"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
