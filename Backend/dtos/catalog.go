package dtos

type CategoryDto struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	ParentID    *uint  `json:"parentId"`
	Active      bool   `json:"active"`
}

type BrandDto struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

type ProductDto struct {
	SKU             string  `json:"sku" binding:"required"`
	Barcode         string  `json:"barcode"`
	Name            string  `json:"name" binding:"required"`
	Description     string  `json:"description"`
	CategoryID      *uint   `json:"categoryId"`
	BrandID         *uint   `json:"brandId"`
	UnitID          uint    `json:"unitId" binding:"required"`
	PurchasePrice   float64 `json:"purchasePrice" binding:"gte=0"`
	SellingPrice    float64 `json:"sellingPrice" binding:"gte=0"`
	MinimumStock    float64 `json:"minimumStock" binding:"gte=0"`
	MaximumStock    float64 `json:"maximumStock" binding:"gte=0"`
	ReorderLevel    float64 `json:"reorderLevel" binding:"gte=0"`
	ReorderQuantity float64 `json:"reorderQuantity" binding:"gte=0"`
	BatchNumber     string  `json:"batchNumber"`
	SerialNumber    string  `json:"serialNumber"`
	Active          bool    `json:"active"`
}
