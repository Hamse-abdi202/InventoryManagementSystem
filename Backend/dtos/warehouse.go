package dtos

type WarehouseDto struct {
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code" binding:"required"`
	Address string `json:"address"`
	City    string `json:"city"`
	Country string `json:"country"`
	Active  bool   `json:"active"`
}

type StockAdjustmentDto struct {
	WarehouseID uint    `json:"warehouseId" binding:"required"`
	ProductID   uint    `json:"productId" binding:"required"`
	ActualQty   float64 `json:"actualQty" binding:"gte=0"`
	Reason      string  `json:"reason" binding:"required"`
}

type StockMoveDto struct {
	WarehouseID uint    `json:"warehouseId" binding:"required"`
	ProductID   uint    `json:"productId" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"gt=0"`
	Reason      string  `json:"reason"`
}

type StockTransferDto struct {
	SourceWarehouseID      uint                   `json:"sourceWarehouseId" binding:"required"`
	DestinationWarehouseID uint                   `json:"destinationWarehouseId" binding:"required"`
	Notes                  string                 `json:"notes"`
	Items                  []StockTransferItemDto `json:"items" binding:"required,min=1"`
}

type StockTransferItemDto struct {
	ProductID uint    `json:"productId" binding:"required"`
	Quantity  float64 `json:"quantity" binding:"gt=0"`
}
