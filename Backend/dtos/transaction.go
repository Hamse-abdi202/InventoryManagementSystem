package dtos

type PurchaseItemDto struct {
	ProductID uint    `json:"productId" binding:"required"`
	Quantity  float64 `json:"quantity" binding:"gt=0"`
	UnitCost  float64 `json:"unitCost" binding:"gte=0"`
	Discount  float64 `json:"discount" binding:"gte=0"`
	Tax       float64 `json:"tax" binding:"gte=0"`
}

type PurchaseOrderDto struct {
	SupplierID      uint              `json:"supplierId" binding:"required"`
	WarehouseID     uint              `json:"warehouseId" binding:"required"`
	Discount        float64           `json:"discount" binding:"gte=0"`
	AdditionalCosts float64           `json:"additionalCosts" binding:"gte=0"`
	Items           []PurchaseItemDto `json:"items" binding:"required,min=1"`
}

type PurchaseReceiptDto struct {
	Items []PurchaseReceiptItemDto `json:"items" binding:"required,min=1"`
}

type PurchaseReceiptItemDto struct {
	PurchaseItemID uint    `json:"purchaseItemId" binding:"required"`
	Quantity       float64 `json:"quantity" binding:"gt=0"`
}

type SalesItemDto struct {
	ProductID uint    `json:"productId" binding:"required"`
	Quantity  float64 `json:"quantity" binding:"gt=0"`
	UnitPrice float64 `json:"unitPrice" binding:"gte=0"`
	Discount  float64 `json:"discount" binding:"gte=0"`
	Tax       float64 `json:"tax" binding:"gte=0"`
}

type SalesOrderDto struct {
	CustomerID  *uint          `json:"customerId"`
	WarehouseID uint           `json:"warehouseId" binding:"required"`
	Discount    float64        `json:"discount" binding:"gte=0"`
	Items       []SalesItemDto `json:"items" binding:"required,min=1"`
}

type SalesFulfillmentDto struct {
	Items []SalesFulfillmentItemDto `json:"items" binding:"required,min=1"`
}

type SalesFulfillmentItemDto struct {
	SalesItemID uint    `json:"salesItemId" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"gt=0"`
}

type PaymentDto struct {
	TransactionType string  `json:"transactionType" binding:"required,oneof=PURCHASE SALE"`
	TransactionID   uint    `json:"transactionId" binding:"required"`
	Amount          float64 `json:"amount" binding:"gt=0"`
	Method          string  `json:"method" binding:"required"`
}
